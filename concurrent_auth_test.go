package zabbix

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// TestConcurrentAuthenticateLogsInOnce checks that callers that find the session ended at the same
// time share one new session, as the others would stay open on the server.
func TestConcurrentAuthenticateLogsInOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		live, logins := "", 0
		client, err := NewClient("http://zabbix.test", WithUserPass("u", "p"),
			WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				var request struct {
					Method string
					Params json.RawMessage
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					return nil, err
				}
				time.Sleep(time.Second) // long enough for the other callers to send the same request
				mu.Lock()
				defer mu.Unlock()
				switch request.Method {
				case "apiinfo.version":
					return jsonResponse(`"result":"8.0.0"`), nil
				case "user.login":
					logins++
					live = fmt.Sprintf("session-%d", logins)
					return jsonResponse(`"result":"` + live + `"`), nil
				case "user.checkAuthentication":
					var params struct{ SessionID string }
					if err := json.Unmarshal(request.Params, &params); err != nil {
						return nil, err
					}
					if params.SessionID == live {
						return jsonResponse(`"result":{"userid":"1"}`), nil
					}
				}
				return jsonResponse(`"error":{"code":-32602,"message":"Invalid params.","data":"Session terminated, re-login, please."}`), nil
			})}))
		if err != nil {
			t.Fatal(err)
		}
		if err := client.Authenticate(t.Context()); err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		live, logins = "", 0 // the session ends
		mu.Unlock()

		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				if err := client.Authenticate(t.Context()); err != nil {
					t.Errorf("Authenticate() error: %v", err)
				}
			})
		}
		wg.Wait()
		if logins != 1 {
			t.Errorf("10 concurrent calls logged in %d times, want 1", logins)
		}
	})
}

// TestWaitingAuthenticateStopsWithContext checks that a call waiting for another one can be cancelled.
func TestWaitingAuthenticateStopsWithContext(t *testing.T) {
	client, err := NewClient(hangingServer(t, nil), WithUserPass("u", "p"))
	if err != nil {
		t.Fatal(err)
	}
	client.(*zabbixClient).authenticating <- struct{}{} // another call is running
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := client.Authenticate(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("Authenticate() error = %v, want context.Canceled", err)
	}
}
