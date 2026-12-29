//go:build integration

package zabbix_test

import (
	"context"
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
	if err := client.Authenticate(); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	first := zabbix.SessionToken(client)
	if first == "" {
		t.Fatal("no session token after Authenticate")
	}

	// Every user.login returns a new session ID, so an unchanged token means no new session.
	for i := 0; i < 3; i++ {
		if err := client.Authenticate(); err != nil {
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
	if err := client.Authenticate(); err != nil {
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
