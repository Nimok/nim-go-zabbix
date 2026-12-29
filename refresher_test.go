package zabbix

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// jsonResponse returns a JSON-RPC response with member, its result or error.
func jsonResponse(member string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{},
		Body: io.NopCloser(strings.NewReader(`{"jsonrpc":"2.0","id":1,` + member + `}`))}
}

// newRefresherClient returns a client on an in-memory server that counts the refreshes, for use with
// synctest: each Authenticate sends one apiinfo.version.
func newRefresherClient(t *testing.T, opts ...ClientOption) (Client, *atomic.Int64) {
	t.Helper()
	var refreshes atomic.Int64
	client, err := NewClient("http://zabbix.test", append([]ClientOption{WithAPIToken("t"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			body, _ := io.ReadAll(r.Body)
			if bytes.Contains(body, []byte(`"apiinfo.version"`)) {
				refreshes.Add(1)
				return jsonResponse(`"result":"8.0.0"`), nil
			}
			return jsonResponse(`"result":{"userid":"1"}`), nil
		})})}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return client, &refreshes
}

func TestTokenRefresherLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, refreshes := newRefresherClient(t)
		// check lets 5 intervals pass and checks how many refreshes they caused.
		check := func(step string, want int64) {
			t.Helper()
			refreshes.Store(0)
			time.Sleep(5*time.Minute + time.Second)
			synctest.Wait()
			if got := refreshes.Load(); got != want {
				t.Errorf("%s: %d refreshes in 5 intervals, want %d", step, got, want)
			}
		}

		client.StopTokenRefresher() // never started
		for _, interval := range []time.Duration{0, -time.Second} {
			if err := client.StartTokenRefresher(interval); err == nil {
				t.Errorf("StartTokenRefresher(%s) returned nil, want an error", interval)
			}
		}
		if err := client.StartTokenRefresher(time.Minute); err != nil {
			t.Fatalf("StartTokenRefresher() after a rejected interval: %v", err)
		}
		if err := client.StartTokenRefresher(time.Minute); !errors.Is(err, ErrTokenRefresherRunning) {
			t.Errorf("second StartTokenRefresher() error = %v, want ErrTokenRefresherRunning", err)
		}
		check("started twice", 5)

		client.StopTokenRefresher()
		client.StopTokenRefresher()
		check("stopped twice", 0)

		if err := client.StartTokenRefresher(time.Minute); err != nil {
			t.Fatalf("StartTokenRefresher() after a stop: %v", err)
		}
		check("restarted", 5)
		client.StopTokenRefresher() // synctest fails the test if a refresher goroutine is left
	})
}

// TestConcurrentStartTokenRefresher checks that only one of several simultaneous starts succeeds.
func TestConcurrentStartTokenRefresher(t *testing.T) {
	client, _ := newRefresherClient(t)
	defer client.StopTokenRefresher()
	var started atomic.Int64
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if client.StartTokenRefresher(time.Hour) == nil {
				started.Add(1)
			}
		})
	}
	wg.Wait()
	if got := started.Load(); got != 1 {
		t.Errorf("%d of 20 starts succeeded, want 1", got)
	}
}

// TestStopTokenRefresherCancelsRefresh checks that stopping ends a refresh that waits for the server,
// without reporting it as an error.
func TestStopTokenRefresherCancelsRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var started, ended atomic.Bool
		client, err := NewClient("http://zabbix.test", WithAPIToken("t"),
			WithErrorCallback(func(err error) { t.Errorf("error callback called with %v", err) }),
			WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				started.Store(true)
				<-r.Context().Done()
				ended.Store(true)
				return nil, r.Context().Err()
			})}))
		if err != nil {
			t.Fatal(err)
		}
		if err := client.StartTokenRefresher(time.Minute); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		if !started.Load() || ended.Load() {
			t.Fatal("the refresh isn't waiting for the server")
		}
		client.StopTokenRefresher()
		synctest.Wait()
		if !ended.Load() {
			t.Error("the refresh still waits after StopTokenRefresher")
		}
	})
}

// TestStopTokenRefresherFromCallback checks that the error callback can stop the refresher.
func TestStopTokenRefresherFromCallback(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var client Client
		var calls int
		client, err := NewClient("http://zabbix.test", WithAPIToken("t"),
			WithErrorCallback(func(error) { calls++; client.StopTokenRefresher() }),
			WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return nil, errors.New("server is down")
			})}))
		if err != nil {
			t.Fatal(err)
		}
		if err := client.StartTokenRefresher(time.Minute); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Minute)
		synctest.Wait()
		if calls != 1 {
			t.Errorf("error callback called %d times, want once", calls)
		}
	})
}

// hangingServer answers the methods in answers and never answers any other.
func hangingServer(t *testing.T, answers map[string]string) string {
	t.Helper()
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		for method, result := range answers {
			if bytes.Contains(body, []byte(`"`+method+`"`)) {
				io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":`+result+`}`)
				return
			}
		}
		select {
		case <-r.Context().Done():
		case <-done:
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(done) })
	return srv.URL
}

// TestAuthenticateStopsWithContext checks that the context reaches each request Authenticate makes.
func TestAuthenticateStopsWithContext(t *testing.T) {
	for _, tt := range []struct {
		name    string
		session string // a session the client already has
		answers map[string]string
	}{
		{"version detection", "", nil},
		{"login", "", map[string]string{"apiinfo.version": `"8.0.0"`}},
		{"session check", "live", map[string]string{"apiinfo.version": `"8.0.0"`, "user.login": `"new"`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(hangingServer(t, tt.answers), WithUserPass("u", "p"))
			if err != nil {
				t.Fatal(err)
			}
			client.(*zabbixClient).bearerToken = tt.session
			ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
			defer cancel()
			if err := client.Authenticate(ctx); !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("Authenticate() error = %v, want context.DeadlineExceeded", err)
			}
			if got := SessionToken(client); got != tt.session {
				t.Errorf("session after a cancelled Authenticate = %q, want %q", got, tt.session)
			}
		})
	}
}

// TestFailedSessionCheckKeepsSession checks that Authenticate doesn't log in again when it couldn't
// find out whether the session is still live: that would leave the old one open on the server.
func TestFailedSessionCheckKeepsSession(t *testing.T) {
	server := hangingServer(t, map[string]string{"apiinfo.version": `"8.0.0"`, "user.login": `"new"`})
	client, err := NewClient(server, WithUserPass("u", "p"), WithHTTPClient(&http.Client{Timeout: 100 * time.Millisecond}))
	if err != nil {
		t.Fatal(err)
	}
	client.(*zabbixClient).bearerToken = "live"
	if err := client.Authenticate(t.Context()); err == nil {
		t.Error("Authenticate() returned no error, want the timeout of the session check")
	}
	if got := SessionToken(client); got != "live" {
		t.Errorf("session after a failed check = %q, want the old one kept", got)
	}
}

// TestCancelWhileReadingResponse checks that the context error can be found when the response stops
// halfway.
func TestCancelWhileReadingResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		io.WriteString(w, `{"jsonrpc":"2.0","result":[`)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	t.Cleanup(srv.Close)
	client, err := NewClient(srv.URL, WithAPIToken("t"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := client.HostGet(ctx, HostGetParameters{}); !errors.Is(err, context.DeadlineExceeded) ||
		!strings.Contains(err.Error(), "json decode error") {
		t.Errorf("HostGet() error = %v, want context.DeadlineExceeded while decoding", err)
	}
}

// TestHTTPClientTimeout checks that login and API calls use the client's HTTP client and its timeout.
func TestHTTPClientTimeout(t *testing.T) {
	client, err := NewClient(hangingServer(t, map[string]string{"apiinfo.version": `"8.0.0"`}), WithUserPass("u", "p"),
		WithHTTPClient(&http.Client{Timeout: 100 * time.Millisecond}))
	if err != nil {
		t.Fatal(err)
	}
	_, getErr := client.HostGet(t.Context(), HostGetParameters{})
	for name, err := range map[string]error{"Authenticate": client.Authenticate(t.Context()), "HostGet": getErr} {
		var timeout interface{ Timeout() bool }
		if !errors.As(err, &timeout) || !timeout.Timeout() {
			t.Errorf("%s() error = %v, want a timeout", name, err)
		}
	}
}

func TestNewClientHTTPClient(t *testing.T) {
	client, err := NewClient("http://zabbix.test", WithAPIToken("t"))
	if err != nil {
		t.Fatal(err)
	}
	if got := client.(*zabbixClient).httpClient.Timeout; got != DefaultTimeout {
		t.Errorf("default timeout = %s, want %s", got, DefaultTimeout)
	}
	for name, opt := range map[string]ClientOption{"HTTP client": WithHTTPClient(nil), "error callback": WithErrorCallback(nil)} {
		if _, err := NewClient("http://zabbix.test", WithAPIToken("t"), opt); err == nil {
			t.Errorf("NewClient() with a nil %s returned no error", name)
		}
	}
}

func TestClientWithoutAnyAuthMethod(t *testing.T) {
	if _, err := NewClient("http://zabbix.test"); err == nil {
		t.Error("NewClient() without credentials returned no error")
	}
}
