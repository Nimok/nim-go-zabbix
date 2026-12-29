package zabbix

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestParseVersion(t *testing.T) {
	tests := []struct {
		in   string
		want Version
	}{
		{"7.0.12", Version{7, 0, 12}},
		{"7.4.0", Version{7, 4, 0}},
		{"8.0.0", Version{8, 0, 0}},
		{"8.0", Version{8, 0, 0}},
		{"8.0.0rc1", Version{8, 0, 0}},
		{"8.0.1beta2", Version{8, 0, 1}},
		{" 7.2.3\n", Version{7, 2, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseVersion(tt.in)
			if err != nil {
				t.Fatalf("ParseVersion(%q) returned error: %v", tt.in, err)
			}
			if got != tt.want {
				t.Fatalf("ParseVersion(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseVersionInvalid(t *testing.T) {
	for _, in := range []string{"", "8", "x.0.0", "8.x.0", "8.0.x", "8.0.", "-1.0.0", "8.-1.0"} {
		t.Run(in, func(t *testing.T) {
			_, err := ParseVersion(in)
			if !errors.Is(err, ErrInvalidVersion) {
				t.Fatalf("ParseVersion(%q) error = %v, want ErrInvalidVersion", in, err)
			}
		})
	}
}

func TestVersionAtLeast(t *testing.T) {
	tests := []struct {
		v            Version
		major, minor int
		want         bool
	}{
		{Version{8, 0, 0}, 8, 0, true},
		{Version{8, 0, 0}, 7, 4, true},
		{Version{7, 4, 5}, 8, 0, false},
		{Version{7, 4, 0}, 7, 2, true},
		{Version{7, 0, 9}, 7, 2, false},
		{Version{}, 7, 0, false},
	}
	for _, tt := range tests {
		if got := tt.v.AtLeast(tt.major, tt.minor); got != tt.want {
			t.Errorf("%v.AtLeast(%d, %d) = %v, want %v", tt.v, tt.major, tt.minor, got, tt.want)
		}
	}
}

func TestVersionStringAndIsZero(t *testing.T) {
	if got := (Version{8, 0, 2}).String(); got != "8.0.2" {
		t.Errorf("String() = %q, want %q", got, "8.0.2")
	}
	if !(Version{}).IsZero() {
		t.Error("zero Version should report IsZero")
	}
	if (Version{Major: 7}).IsZero() {
		t.Error("non-zero Version should not report IsZero")
	}
}

// fakeZabbix answers apiinfo.version with version (or with errMsg as a JSON-RPC error)
// and any other method with an empty list, recording the Authorization header and params per method.
type fakeZabbix struct {
	version string
	errMsg  string

	mu      sync.Mutex
	headers map[string]string
	params  map[string]json.RawMessage
}

func (f *fakeZabbix) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	f.mu.Lock()
	f.headers[req.Method] = r.Header.Get("Authorization")
	f.params[req.Method] = req.Params
	f.mu.Unlock()

	resp := map[string]any{"jsonrpc": "2.0", "id": 1}
	switch {
	case req.Method == "apiinfo.version" && f.errMsg != "":
		resp["error"] = map[string]any{"code": -32500, "message": "Application error.", "data": f.errMsg}
	case req.Method == "apiinfo.version":
		resp["result"] = f.version
	default:
		resp["result"] = []any{}
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func (f *fakeZabbix) header(method string) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	h, ok := f.headers[method]
	return h, ok
}

// sentParams returns the params of the last call of method, decoded into a map.
func (f *fakeZabbix) sentParams(t *testing.T, method string) map[string]any {
	t.Helper()
	f.mu.Lock()
	raw, ok := f.params[method]
	f.mu.Unlock()
	if !ok {
		t.Fatalf("%s was not sent to the server", method)
	}
	var params map[string]any
	if err := json.Unmarshal(raw, &params); err != nil {
		t.Fatalf("%s params %s: %v", method, raw, err)
	}
	return params
}

func newFakeZabbix(t *testing.T, version, errMsg string) (*fakeZabbix, string) {
	t.Helper()
	f := &fakeZabbix{version: version, errMsg: errMsg, headers: map[string]string{}, params: map[string]json.RawMessage{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, srv.URL
}

func TestAuthenticateDetectsVersion(t *testing.T) {
	fake, url := newFakeZabbix(t, "8.0.1", "")

	client, err := NewClient(url, WithAPIToken("secret-token"))
	if err != nil {
		t.Fatal(err)
	}

	if v := client.ServerVersion(); !v.IsZero() {
		t.Fatalf("ServerVersion() before Authenticate = %v, want zero", v)
	}

	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}

	if got, want := client.ServerVersion(), (Version{8, 0, 1}); got != want {
		t.Fatalf("ServerVersion() = %v, want %v", got, want)
	}

	h, ok := fake.header("apiinfo.version")
	if !ok {
		t.Fatal("apiinfo.version was not called")
	}
	if h != "" {
		t.Fatalf("apiinfo.version sent Authorization %q, want none", h)
	}

	// Authenticated calls must still carry the token.
	if _, err := client.HostGet(context.Background(), HostGetParameters{}); err != nil {
		t.Fatalf("HostGet() error: %v", err)
	}
	if h, _ := fake.header("host.get"); h != "Bearer secret-token" {
		t.Fatalf("host.get sent Authorization %q, want %q", h, "Bearer secret-token")
	}
}

func TestAuthenticateFailsOnInvalidVersion(t *testing.T) {
	_, url := newFakeZabbix(t, "not-a-version", "")

	client, err := NewClient(url, WithAPIToken("secret-token"))
	if err != nil {
		t.Fatal(err)
	}

	err = client.Authenticate(context.Background())
	if !errors.Is(err, ErrInvalidVersion) {
		t.Fatalf("Authenticate() error = %v, want ErrInvalidVersion", err)
	}
	if v := client.ServerVersion(); !v.IsZero() {
		t.Fatalf("ServerVersion() after failed detection = %v, want zero", v)
	}
}

func TestAuthenticateFailsOnVersionAPIError(t *testing.T) {
	_, url := newFakeZabbix(t, "", "version lookup broke")

	client, err := NewClient(url, WithAPIToken("secret-token"))
	if err != nil {
		t.Fatal(err)
	}

	err = client.Authenticate(context.Background())
	if err == nil {
		t.Fatal("Authenticate() returned nil error, want the apiinfo.version API error")
	}
	if msg := err.Error(); !strings.Contains(msg, "detect zabbix version") || !strings.Contains(msg, "version lookup broke") {
		t.Fatalf("Authenticate() error = %q, want the wrapped apiinfo.version API error", msg)
	}
}
