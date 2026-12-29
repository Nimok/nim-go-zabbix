package zabbix

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestProxyCreateRequest checks that ProxyCreate leaves out what the server rejects from each proxy,
// without changing the caller's.
func TestProxyCreateRequest(t *testing.T) {
	fake, url := newFakeZabbix(t, "8.0.0", "")
	client := authenticatedClient(t, url)
	fromGet := func() Proxy {
		return Proxy{Name: "a", OperatingMode: new(ProxyOperatingModeActive), LastAccess: 1, Version: 80000, Compatibility: 1, State: 2, HostsCount: 1,
			Hosts: []Host{{HostID: "1", Host: "h", Name: "h", Tags: []Tag{}}}, AssignedHosts: []Host{{HostID: "2"}}}
	}
	params := []Proxy{fromGet(), fromGet()}
	params[1].Name, params[1].Hosts = "b", []Host{}
	if _, err := client.ProxyCreate(t.Context(), params); err != nil {
		t.Fatal(err)
	}

	want := []any{
		map[string]any{"name": "a", "operating_mode": 0.0, "hosts": []any{map[string]any{"hostid": "1"}}},
		map[string]any{"name": "b", "operating_mode": 0.0, "hosts": []any{}},
	}
	if got := sentProxies(t, fake); !reflect.DeepEqual(got, want) {
		t.Errorf("sent %v, want %v", got, want)
	}
	if !reflect.DeepEqual(params[0], fromGet()) {
		t.Errorf("ProxyCreate() changed the caller's proxy to %+v", params[0])
	}
}

// sentProxies returns the params of the last proxy.create call.
func sentProxies(t *testing.T, fake *fakeZabbix) []any {
	t.Helper()
	fake.mu.Lock()
	defer fake.mu.Unlock()
	var params []any
	if err := json.Unmarshal(fake.params["proxy.create"], &params); err != nil {
		t.Fatalf("proxy.create params %s: %v", fake.params["proxy.create"], err)
	}
	return params
}
