package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type AuthRequest struct {
	JSONRPC string            `json:"jsonrpc"`
	Method  string            `json:"method"`
	Params  map[string]string `json:"params"`
	ID      int               `json:"id"`
}

type authResponse struct {
	JSONRPC string `json:"jsonrpc"`
	Result  string `json:"result"`
	ID      int    `json:"id"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    string `json:"data"`
	} `json:"error,omitempty"`
}

// Authenticate detects the Zabbix server version (see ServerVersion) and then logs in,
// or with an API token, starts using that token. A failed version detection fails the
// call. The token refresher calls it again, which also picks up a server upgrade.
//
// With a username and password, a client that still has a live session keeps it (and
// extends it) instead of logging in again, so repeated calls don't leave sessions open
// on the server. It logs in again only when there's no session or it has ended.
func (client *zabbixClient) Authenticate() error {
	if err := client.detectVersion(context.Background()); err != nil {
		return err
	}

	if client.apiToken != "" {
		client.bearerTokenLock.Lock()
		client.bearerToken = client.apiToken
		client.bearerTokenLock.Unlock()
		return nil
	}

	client.bearerTokenLock.RLock()
	session := client.bearerToken
	client.bearerTokenLock.RUnlock()
	if session != "" && client.sessionActive(session) {
		return nil
	}

	authReq := AuthRequest{
		JSONRPC: "2.0",
		Method:  "user.login",
		Params: map[string]string{
			"username": client.username,
			"password": client.password,
		},
		ID: 1,
	}

	reqBody, err := json.Marshal(authReq)
	if err != nil {
		return err
	}

	resp, err := http.Post(client.url, "application/json-rpc", bytes.NewBuffer(reqBody))
	if err != nil {
		return fmt.Errorf("auth request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var authResp authResponse
	err = json.Unmarshal(body, &authResp)
	if err != nil {
		return err
	}

	if authResp.Error != nil {
		return fmt.Errorf("auth failed: %s", authResp.Error.Data)
	}

	client.bearerTokenLock.Lock()
	client.bearerToken = authResp.Result
	client.bearerTokenLock.Unlock()
	return nil
}

// sessionActive reports whether sessionID is a live session, and extends it if so.
// Any error counts as not active: logging in again then reports a real failure.
func (client *zabbixClient) sessionActive(sessionID string) bool {
	var user map[string]any
	// user.checkAuthentication must be called without an Authorization header.
	err := client.doRequest(context.Background(), "user.checkAuthentication",
		map[string]string{"sessionid": sessionID}, &user, "")
	return err == nil
}
