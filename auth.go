package zabbix

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrTokenRefresherRunning is returned by StartTokenRefresher when the refresher is already running.
var ErrTokenRefresherRunning = errors.New("token refresher is already running")

// Authenticate detects the Zabbix server version (see ServerVersion) and then logs in,
// or with an API token, starts using that token. A failed version detection fails the
// call. The token refresher calls it again, which also picks up a server upgrade.
//
// With a username and password, a client that still has a live session keeps it (and
// extends it) instead of logging in again, so repeated calls don't leave sessions open
// on the server. It logs in again only when there's no session or it has ended.
func (client *zabbixClient) Authenticate(ctx context.Context) error {
	if err := client.detectVersion(ctx); err != nil {
		return err
	}

	if client.apiToken != "" {
		client.setBearerToken(client.apiToken)
		return nil
	}

	client.bearerTokenLock.RLock()
	session := client.bearerToken
	client.bearerTokenLock.RUnlock()
	if session != "" && client.sessionActive(ctx, session) {
		return nil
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
// Any error counts as not active: logging in again then reports a real failure.
func (client *zabbixClient) sessionActive(ctx context.Context, sessionID string) bool {
	var user map[string]any
	// user.checkAuthentication must be called without an Authorization header.
	err := client.doRequest(ctx, "user.checkAuthentication",
		map[string]string{"sessionid": sessionID}, &user, "")
	return err == nil
}

// StartTokenRefresher calls Authenticate every refreshInterval in the background, until
// StopTokenRefresher is called. Errors go to the callback set with WithErrorCallback.
//
// It returns an error if refreshInterval isn't positive, and ErrTokenRefresherRunning if the
// refresher is already running; to change the interval, stop it first.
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

// StopTokenRefresher stops the token refresher and cancels a refresh in progress. It does nothing
// if the refresher isn't running, and the refresher can be started again afterwards. It doesn't
// wait for a running error callback, so the callback may call it.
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
