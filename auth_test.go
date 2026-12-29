//go:build integration

package zabbix_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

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

// newAPIToken creates an API token for the Admin user, deleted when the test ends.
func newAPIToken(t *testing.T, params zabbix.Token) string {
	t.Helper()
	client := newAuthenticatedClient(t)
	params.Name = t.Name()
	params.UserID = "1"
	created, err := client.TokenCreate(t.Context(), params)
	if err != nil {
		t.Fatalf("TokenCreate() error: %v", err)
	}
	t.Cleanup(func() {
		if _, err := client.TokenDelete(context.Background(), created.TokenIDs); err != nil {
			t.Errorf("TokenDelete() error: %v", err)
		}
	})
	generated, err := client.TokenGenerate(t.Context(), created.TokenIDs)
	if err != nil {
		t.Fatalf("TokenGenerate() error: %v", err)
	}
	return generated[0].Token
}

func TestAuthenticateWithAPIToken(t *testing.T) {
	const disabled = 1
	for _, tt := range []struct {
		name    string
		token   func(*testing.T) string
		wantErr string // details of the APIError
	}{
		{"working", func(t *testing.T) string { return newAPIToken(t, zabbix.Token{}) }, ""},
		{"unknown", func(*testing.T) string { return strings.Repeat("deadbeef", 8) }, "Not authorized."},
		{"disabled", func(t *testing.T) string { return newAPIToken(t, zabbix.Token{Status: disabled}) }, "Not authorized."},
		{"expired", func(t *testing.T) string {
			return newAPIToken(t, zabbix.Token{ExpiresAt: time.Now().Add(-time.Hour).Unix()})
		}, "API token expired."},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client, err := zabbix.NewClient(url, zabbix.WithAPIToken(tt.token(t)))
			if err != nil {
				t.Fatal(err)
			}
			err = client.Authenticate(t.Context())
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("Authenticate() error: %v", err)
				}
				return
			}
			var apiErr *zabbix.APIError
			if !errors.As(err, &apiErr) || apiErr.Data != tt.wantErr {
				t.Errorf("Authenticate() error = %v, want an APIError with %q", err, tt.wantErr)
			}
			if errors.Is(err, zabbix.ErrSessionTerminated) {
				t.Errorf("Authenticate() error %v matches ErrSessionTerminated", err)
			}
		})
	}
}

// TestLogoutKeepsAPIToken checks that Logout succeeds with an API token and leaves the token working.
func TestLogoutKeepsAPIToken(t *testing.T) {
	client, err := zabbix.NewClient(url, zabbix.WithAPIToken(token))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(t.Context()); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	if ok, err := client.Logout(t.Context()); !ok || err != nil {
		t.Errorf("Logout() = %v, %v, want true and no error", ok, err)
	}
	if _, err := client.HostGet(t.Context(), zabbix.HostGetParameters{}); err != nil {
		t.Errorf("HostGet() after Logout: %v", err)
	}
	if err := client.Authenticate(t.Context()); err != nil {
		t.Errorf("Authenticate() after Logout: %v", err)
	}
}
