package zabbix

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrTokenRefresherRunning is returned by StartTokenRefresher when the refresher is already running.
var ErrTokenRefresherRunning = errors.New("token refresher is already running")

func (client *zabbixClient) Authenticate(ctx context.Context) error {
	if err := client.detectVersion(ctx); err != nil {
		return err
	}

	if client.apiToken != "" {
		// Set before the check, so a check that only timed out doesn't leave the client without its token.
		client.setBearerToken(client.apiToken)
		if err := client.checkAuthentication(ctx, "token", client.apiToken); err != nil {
			return fmt.Errorf("check api token: %w", err)
		}
		return nil
	}

	client.bearerTokenLock.RLock()
	session := client.bearerToken
	client.bearerTokenLock.RUnlock()
	if session != "" {
		active, err := client.sessionActive(ctx, session)
		if err != nil {
			return fmt.Errorf("check session: %w", err)
		}
		if active {
			return nil
		}
	}

	// user.login must be called without an Authorization header.
	var newSession string
	err := client.doRequest(ctx, "user.login",
		map[string]string{"username": client.username, "password": client.password}, &newSession, "")
	if err != nil {
		return fmt.Errorf("auth failed: %w", err)
	}
	client.setBearerToken(newSession)
	return nil
}

func (client *zabbixClient) setBearerToken(token string) {
	client.bearerTokenLock.Lock()
	defer client.bearerTokenLock.Unlock()
	client.bearerToken = token
}

// sessionActive reports whether sessionID is a live session, and extends it if so.
// Only an answer from the API counts as not active. After any other error, such as a timeout, the
// session may still be live, and logging in again would leave it open on the server.
func (client *zabbixClient) sessionActive(ctx context.Context, sessionID string) (bool, error) {
	err := client.checkAuthentication(ctx, "sessionid", sessionID)
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return false, nil
	}
	return err == nil, err
}

// checkAuthentication asks the server whether a credential is valid; param is "sessionid" or "token".
func (client *zabbixClient) checkAuthentication(ctx context.Context, param, credential string) error {
	var user map[string]any
	// user.checkAuthentication must be called without an Authorization header.
	return client.doRequest(ctx, "user.checkAuthentication", map[string]string{param: credential}, &user, "")
}

func (c *zabbixClient) StartTokenRefresher(refreshInterval time.Duration) error {
	if refreshInterval <= 0 {
		return fmt.Errorf("token refresh interval must be positive, got %s", refreshInterval)
	}

	c.refresherLock.Lock()
	defer c.refresherLock.Unlock()
	if c.stopRefresher != nil {
		return ErrTokenRefresherRunning
	}

	ctx, cancel := context.WithCancel(context.Background())
	c.stopRefresher = cancel
	go c.refreshToken(ctx, refreshInterval)
	return nil
}

func (c *zabbixClient) StopTokenRefresher() {
	c.refresherLock.Lock()
	defer c.refresherLock.Unlock()
	if c.stopRefresher != nil {
		c.stopRefresher()
		c.stopRefresher = nil
	}
}

func (c *zabbixClient) refreshToken(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			// An error after stopping is only the cancelled refresh.
			if err := c.Authenticate(ctx); err != nil && ctx.Err() == nil {
				c.errorCallback(err)
			}
		case <-ctx.Done():
			return
		}
	}
}
