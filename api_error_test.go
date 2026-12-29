package zabbix

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestErrSessionTerminated checks that errors.Is tells an ended session from other errors, also those
// with the same code, and that errors.As finds the APIError either way.
func TestErrSessionTerminated(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  APIError
		want bool
	}{
		{"session ended", APIError{-32602, "Invalid params.", "Session terminated, re-login, please."}, true},
		{"unknown API token", APIError{-32602, "Invalid params.", "Not authorized."}, false},
		{"rejected field", APIError{-32602, "Invalid params.", `Invalid parameter "/1": unexpected parameter "hostid".`}, false},
		{"other code", APIError{-32500, "Application error.", "Session terminated, re-login, please."}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := errorClient(t, tt.err).HostGet(t.Context(), HostGetParameters{})
			if got := errors.Is(err, ErrSessionTerminated); got != tt.want {
				t.Errorf("errors.Is(%v, ErrSessionTerminated) = %v, want %v", err, got, tt.want)
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) || *apiErr != tt.err {
				t.Errorf("HostGet() error = %v, want the APIError %v", err, &tt.err)
			}
		})
	}
}

// errorClient returns a client on a server that answers every request with apiErr.
func errorClient(t *testing.T, apiErr APIError) Client {
	t.Helper()
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "error": apiErr})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write(body) }))
	t.Cleanup(srv.Close)
	client, err := NewClient(srv.URL, WithUserPass("u", "p"))
	if err != nil {
		t.Fatal(err)
	}
	return client
}
