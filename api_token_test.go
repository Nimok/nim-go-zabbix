package zabbix

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// TestAuthenticateChecksAPIToken checks that Authenticate asks the server about the token, without an
// Authorization header: the server rejects user.checkAuthentication with one.
func TestAuthenticateChecksAPIToken(t *testing.T) {
	fake, url := newFakeZabbix(t, "8.0.0", "")
	client := authenticatedClient(t, url)
	for range 2 { // the second time, the client already sends the token with other calls
		if got := fake.sentParams(t, "user.checkAuthentication"); len(got) != 1 || got["token"] != "secret-token" {
			t.Errorf("user.checkAuthentication params = %v, want only the token", got)
		}
		if h, _ := fake.header("user.checkAuthentication"); h != "" {
			t.Errorf("user.checkAuthentication sent Authorization %q, want none", h)
		}
		if err := client.Authenticate(t.Context()); err != nil {
			t.Fatalf("second Authenticate() error: %v", err)
		}
	}
}

func TestLogoutWithAPIToken(t *testing.T) {
	fake, url := newFakeZabbix(t, "8.0.0", "")
	client := authenticatedClient(t, url)
	if ok, err := client.Logout(t.Context()); !ok || err != nil {
		t.Errorf("Logout() = %v, %v, want true and no error", ok, err)
	}
	if _, sent := fake.header("user.logout"); sent {
		t.Error("Logout() sent user.logout, want no request")
	}
	if _, err := client.HostGet(t.Context(), HostGetParameters{}); err != nil {
		t.Fatalf("HostGet() after Logout: %v", err)
	}
	if h, _ := fake.header("host.get"); h != "Bearer secret-token" {
		t.Errorf("host.get after Logout sent Authorization %q, want the token", h)
	}
}

// TestUnansweredAuthenticateKeepsToken checks that the client has its token after Authenticate got no
// answer to one of its requests.
func TestUnansweredAuthenticateKeepsToken(t *testing.T) {
	for _, tt := range []struct {
		name    string
		answers map[string]string
	}{
		{"version detection", nil},
		{"token check", map[string]string{"apiinfo.version": `"8.0.0"`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(hangingServer(t, tt.answers), WithAPIToken("t"))
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
			defer cancel()
			if err := client.Authenticate(ctx); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("Authenticate() error = %v, want context.DeadlineExceeded", err)
			}
			if got := SessionToken(client); got != "t" {
				t.Errorf("token = %q, want %q", got, "t")
			}
		})
	}
}

func TestAPITokenWhitespace(t *testing.T) {
	fake, url := newFakeZabbix(t, "8.0.0", "")
	client, err := NewClient(url, WithAPIToken(" secret-token\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(t.Context()); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	if got := fake.sentParams(t, "user.checkAuthentication")["token"]; got != "secret-token" {
		t.Errorf("checked token %q, want it without whitespace", got)
	}
	if _, err := client.HostGet(t.Context(), HostGetParameters{}); err != nil {
		t.Errorf("HostGet() error: %v", err)
	}
}

// TestTokenRefresherReportsAPIToken checks that the error callback hears of a token that stopped
// working, at every refresh until it works again.
func TestTokenRefresherReportsAPIToken(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var expired atomic.Bool
		var reported atomic.Int64
		client, err := NewClient("http://zabbix.test", WithAPIToken("t"),
			WithErrorCallback(func(err error) {
				var apiErr *APIError
				if !errors.As(err, &apiErr) || apiErr.Data != "API token expired." {
					t.Errorf("error callback called with %v, want the server's APIError", err)
				}
				reported.Add(1)
			}),
			WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				body, _ := io.ReadAll(r.Body)
				if bytes.Contains(body, []byte(`"apiinfo.version"`)) {
					return jsonResponse(`"result":"8.0.0"`), nil
				}
				if expired.Load() {
					return jsonResponse(`"error":{"code":-32500,"message":"Application error.","data":"API token expired."}`), nil
				}
				return jsonResponse(`"result":{"userid":"1"}`), nil
			})}))
		if err != nil {
			t.Fatal(err)
		}
		if err := client.StartTokenRefresher(time.Minute); err != nil {
			t.Fatal(err)
		}
		defer client.StopTokenRefresher()

		for _, step := range []struct {
			expired bool
			want    int64
		}{{false, 0}, {true, 2}, {false, 0}} {
			expired.Store(step.expired)
			reported.Store(0)
			time.Sleep(2*time.Minute + time.Second)
			synctest.Wait()
			if got := reported.Load(); got != step.want {
				t.Errorf("expired = %v: %d errors in 2 refreshes, want %d", step.expired, got, step.want)
			}
			if got := SessionToken(client); got != "t" {
				t.Errorf("expired = %v: client has token %q, want it to keep %q", step.expired, got, "t")
			}
		}
	})
}
