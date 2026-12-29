//go:build integration

package zabbix_test

import (
	"context"
	"errors"
	"testing"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// TestAuthenticateReusesSession checks that repeated Authenticate calls (as the token
// refresher makes) keep the one live session instead of opening a new one each time,
// and that a session that has ended is replaced by a fresh login.
func TestAuthenticateReusesSession(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(ctx); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	first := zabbix.SessionToken(client)
	if first == "" {
		t.Fatal("no session token after Authenticate")
	}

	// Every user.login returns a new session ID, so an unchanged token means no new session.
	for i := 0; i < 3; i++ {
		if err := client.Authenticate(ctx); err != nil {
			t.Fatalf("Authenticate() #%d error: %v", i+2, err)
		}
		if got := zabbix.SessionToken(client); got != first {
			t.Fatalf("Authenticate() #%d opened a new session; want the live one kept", i+2)
		}
	}
	if _, err := client.HostGet(ctx, zabbix.HostGetParameters{}); err != nil {
		t.Fatalf("HostGet() with the kept session: %v", err)
	}

	// Logout ends the client's only session.
	if _, err := client.Logout(ctx); err != nil {
		t.Fatalf("Logout() error: %v", err)
	}
	if _, err := client.HostGet(ctx, zabbix.HostGetParameters{}); err == nil {
		t.Fatal("HostGet() after Logout succeeded; want the session ended")
	}

	// With the session gone, Authenticate logs in again.
	if err := client.Authenticate(ctx); err != nil {
		t.Fatalf("Authenticate() after Logout error: %v", err)
	}
	defer client.Logout(ctx)
	if got := zabbix.SessionToken(client); got == first {
		t.Fatal("Authenticate() after Logout kept the ended session")
	}
	if _, err := client.HostGet(ctx, zabbix.HostGetParameters{}); err != nil {
		t.Fatalf("HostGet() after logging in again: %v", err)
	}
}

// TestAPIErrors checks that the code, message and details of a server error can be read, for a failed
// login and for a rejected call.
func TestAPIErrors(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, "not-"+passwd))
	if err != nil {
		t.Fatal(err)
	}
	var apiErr *zabbix.APIError
	if err := client.Authenticate(ctx); !errors.As(err, &apiErr) {
		t.Fatalf("Authenticate() with a wrong password: error = %v, want an APIError", err)
	}
	if apiErr.Code == 0 || apiErr.Message == "" || apiErr.Data == "" {
		t.Errorf("login error = %+v, want code, message and data", *apiErr)
	}

	client, err = zabbix.NewClient(url, zabbix.WithAPIToken(token))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(ctx); err != nil {
		t.Fatal(err)
	}
	_, err = client.HostDelete(ctx, []string{"not-an-id"})
	if !errors.As(err, &apiErr) || apiErr.Code != -32602 {
		t.Errorf("HostDelete() error = %v, want an APIError with code -32602 (invalid params)", err)
	}
}

// TestSessionTerminated checks that the error of a call after the session has ended on the server can
// be recognised, and that Authenticate then logs in again.
func TestSessionTerminated(t *testing.T) {
	ctx := t.Context()
	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(ctx); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	(&rawAPI{token: zabbix.SessionToken(client)}).call(t, "user.logout", []string{}, nil)

	_, err = client.HostGet(ctx, zabbix.HostGetParameters{})
	var apiErr *zabbix.APIError
	if !errors.Is(err, zabbix.ErrSessionTerminated) || !errors.As(err, &apiErr) {
		t.Errorf("HostGet() error = %v, want an APIError that matches ErrSessionTerminated", err)
	}

	if err := client.Authenticate(ctx); err != nil {
		t.Fatalf("Authenticate() after the session ended: %v", err)
	}
	defer client.Logout(context.Background())
	if _, err := client.HostGet(ctx, zabbix.HostGetParameters{}); err != nil {
		t.Errorf("HostGet() after logging in again: %v", err)
	}
}
