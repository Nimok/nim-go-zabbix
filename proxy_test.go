//go:build integration

package zabbix_test

import (
	"context"
	"encoding/json"
	"maps"
	"reflect"
	"strings"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

func TestProxyGet(t *testing.T) {
	ctx := context.Background()
	proxyName := "some-proxy"

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}

	// Authenticate
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("Initial auth failed:", err)
	}

	params := []zabbix.Proxy{{
		Name:          proxyName,
		OperatingMode: new(zabbix.ProxyOperatingModeActive),
	}}

	createResp, err := client.ProxyCreate(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	filter := make(map[string]any, 0)
	filter["name"] = proxyName

	proxies, err := client.ProxyGet(ctx, zabbix.ProxyGetParams{
		GetParams: zabbix.GetParams{
			Filter: filter,
			Output: "extend",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(proxies) == 0 {
		t.Fatal("No proxies found")
	}

	if proxies[0].Name != proxyName {
		t.Fatal("Proxy name does not match")
	}

	_, err = client.ProxyDelete(ctx, createResp.ProxyIDs)
	if err != nil {
		t.Fatal(err)
	}

}

func TestProxyCreateAndDelete(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}

	// Authenticate
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("Initial auth failed:", err)
	}

	params := []zabbix.Proxy{{
		Name:          "my-proxy",
		OperatingMode: new(zabbix.ProxyOperatingModeActive),
	}}

	createResp, err := client.ProxyCreate(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	deleteResp, err := client.ProxyDelete(ctx, createResp.ProxyIDs)
	if err != nil {
		t.Fatal(err)
	}

	if deleteResp.ProxyIDs[0] != createResp.ProxyIDs[0] {
		t.Fatal("proxy id mismatch")
	}

}

func createProxy(ctx context.Context, client zabbix.Client) (proxyId string, err error) {
	params := []zabbix.Proxy{{
		Name:          "my-proxy",
		OperatingMode: new(zabbix.ProxyOperatingModeActive),
	}}

	createResp, err := client.ProxyCreate(ctx, params)
	if err != nil {
		return "", err
	}

	return createResp.ProxyIDs[0], nil
}

func deleteProxy(ctx context.Context, client zabbix.Client, proxyId string) error {

	_, err := client.ProxyDelete(ctx, []string{
		proxyId,
	})
	if err != nil {
		return err
	}

	return nil
}

func TestProxyAPMAndTelemetryTimeout(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("Initial auth failed:", err)
	}
	if !client.ServerVersion().AtLeast(8, 0) {
		t.Skipf("proxy apm and timeout_telemetry_query are Zabbix 8.0+, server is %s", client.ServerVersion())
	}

	wantAttrs := []zabbix.ProxyAPMResourceAttribute{
		{Key: "deployment.environment", Value: "{$ENV}", SignalType: zabbix.ProxyAPMSignalTraces},
		{Key: "service.namespace", Value: "", SignalType: zabbix.ProxyAPMSignalLogs},
	}

	createResp, err := client.ProxyCreate(ctx, []zabbix.Proxy{{
		Name:          "apm-proxy",
		OperatingMode: new(zabbix.ProxyOperatingModeActive),
		// On 8.0 custom timeouts require timeout_telemetry_query along with the others.
		CustomTimeouts:        new(zabbix.ProxyCustomTimeoutsEnabled),
		TimeoutZabbixAgent:    "3s",
		TimeoutSimpleCheck:    "3s",
		TimeoutSNMPAgent:      "3s",
		TimeoutExternalCheck:  "3s",
		TimeoutDBMonitor:      "3s",
		TimeoutHTTPAgent:      "3s",
		TimeoutSSHAgent:       "3s",
		TimeoutTelnetAgent:    "3s",
		TimeoutScript:         "3s",
		TimeoutBrowser:        "3s",
		TimeoutTelemetryQuery: "7s",
		APM: &zabbix.ProxyAPM{
			DataCollectionStatus:         new(zabbix.ProxyAPMDataCollectionEnabled),
			MaxMessagesPerSecond:         new(500),
			AdditionalResourceAttributes: wantAttrs,
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := client.ProxyDelete(ctx, createResp.ProxyIDs); err != nil {
			t.Error("cleanup:", err)
		}
	})

	get := func(selectAPM any) zabbix.Proxy {
		t.Helper()
		proxies, err := client.ProxyGet(ctx, zabbix.ProxyGetParams{
			GetParams: zabbix.GetParams{Output: "extend"},
			ProxyIDs:  createResp.ProxyIDs,
			SelectAPM: selectAPM,
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(proxies) != 1 {
			t.Fatalf("got %d proxies, want 1", len(proxies))
		}
		return proxies[0]
	}

	p := get("extend")
	if p.TimeoutTelemetryQuery != "7s" {
		t.Errorf("TimeoutTelemetryQuery = %q, want %q", p.TimeoutTelemetryQuery, "7s")
	}
	if p.APM == nil {
		t.Fatal("APM not returned with SelectAPM")
	}
	if p.APM.DataCollectionStatus == nil || *p.APM.DataCollectionStatus != zabbix.ProxyAPMDataCollectionEnabled {
		t.Errorf("DataCollectionStatus = %v, want %d", p.APM.DataCollectionStatus, zabbix.ProxyAPMDataCollectionEnabled)
	}
	if p.APM.MaxMessagesPerSecond == nil || *p.APM.MaxMessagesPerSecond != 500 {
		t.Errorf("MaxMessagesPerSecond = %v, want 500", p.APM.MaxMessagesPerSecond)
	}
	if !reflect.DeepEqual(p.APM.AdditionalResourceAttributes, wantAttrs) {
		t.Errorf("AdditionalResourceAttributes = %+v, want %+v", p.APM.AdditionalResourceAttributes, wantAttrs)
	}

	if p := get(nil); p.APM != nil {
		t.Errorf("APM = %+v without SelectAPM, want nil", p.APM)
	}
}

func TestProxyCreateSeveral(t *testing.T) {
	client := newAuthenticatedClient(t)
	api := newRawAPI(t)
	suffix := time.Now().Format("20060102150405.000000")
	first, second := "test-batch-z-"+suffix, "test-batch-a-"+suffix // names not in ID order
	created, err := client.ProxyCreate(t.Context(), []zabbix.Proxy{
		{Name: first, OperatingMode: new(zabbix.ProxyOperatingModeActive)},
		{Name: second, OperatingMode: new(zabbix.ProxyOperatingModePassive)}})
	if err != nil {
		t.Fatalf("ProxyCreate() error: %v", err)
	}
	t.Cleanup(func() { api.call(t, "proxy.delete", created.ProxyIDs, nil) })
	names := map[string]string{}
	var proxies []struct{ ProxyID, Name string }
	api.call(t, "proxy.get", map[string]any{"proxyids": created.ProxyIDs}, &proxies)
	for _, p := range proxies {
		names[p.ProxyID] = p.Name
	}
	if len(created.ProxyIDs) != 2 || names[created.ProxyIDs[0]] != first || names[created.ProxyIDs[1]] != second {
		t.Errorf("ProxyCreate() IDs = %v for proxies %v, want those of %s and %s in this order", created.ProxyIDs, names, first, second)
	}

	valid := "test-batch-valid-" + suffix
	if _, err := client.ProxyCreate(t.Context(), []zabbix.Proxy{
		{Name: valid, OperatingMode: new(zabbix.ProxyOperatingModeActive)},
		{OperatingMode: new(zabbix.ProxyOperatingModeActive)}}); err == nil || !strings.Contains(err.Error(), `"/2"`) {
		t.Errorf("ProxyCreate() with a second proxy without a name: error %v, want one about \"/2\"", err)
	}
	api.call(t, "proxy.get", map[string]any{"filter": map[string]any{"name": valid}}, &proxies)
	if len(proxies) != 0 {
		t.Errorf("ProxyCreate() that failed left %d proxies, want none", len(proxies))
	}
}

// TestProxyCopy creates a proxy with a host, reads it back with its hosts and creates a copy of it.
func TestProxyCopy(t *testing.T) {
	client := newAuthenticatedClient(t)
	api := newRawAPI(t)
	hostID := clearTestHost(t, api, map[string]any{})
	name := "test-copy-" + time.Now().Format("20060102150405.000000")
	create := func(p zabbix.Proxy) string {
		t.Helper()
		created, err := client.ProxyCreate(t.Context(), []zabbix.Proxy{p})
		if err != nil {
			t.Fatalf("ProxyCreate() error: %v", err)
		}
		t.Cleanup(func() {
			api.call(t, "host.update", map[string]any{"hostid": hostID, "monitored_by": 0}, nil)
			api.call(t, "proxy.delete", created.ProxyIDs, nil)
		})
		return created.ProxyIDs[0]
	}
	get := func(id string) zabbix.Proxy {
		t.Helper()
		proxies, err := client.ProxyGet(t.Context(), zabbix.ProxyGetParams{ProxyIDs: []string{id},
			GetParams: zabbix.GetParams{Output: zabbix.SelectExtendedOutput}, SelectHosts: zabbix.SelectExtendedOutput,
			SelectAssignedHosts: zabbix.SelectExtendedOutput})
		if err != nil || len(proxies) != 1 {
			t.Fatalf("ProxyGet() = %d proxies, error %v; want 1", len(proxies), err)
		}
		return proxies[0]
	}

	original := get(create(zabbix.Proxy{Name: name, OperatingMode: new(zabbix.ProxyOperatingModePassive), Address: "192.0.2.1",
		Hosts: []zabbix.Host{{HostID: hostID}}}))
	if len(original.Hosts) != 1 || original.Hosts[0].HostID != hostID || original.Hosts[0].Host == "" {
		t.Fatalf("Hosts = %+v, want host %s with its name", original.Hosts, hostID)
	}
	if original.OperatingMode == nil || *original.OperatingMode != zabbix.ProxyOperatingModePassive {
		t.Errorf("OperatingMode = %v, want passive", deref(original.OperatingMode))
	}
	copied := original
	copied.ProxyID, copied.Name = "", name+"-copy"
	if hosts := get(create(copied)).Hosts; len(hosts) != 1 || hosts[0].HostID != hostID {
		t.Errorf("Hosts of the copy = %+v, want host %s", hosts, hostID)
	}
}

// TestProxyCreateWithoutMode checks that the server reports a forgotten OperatingMode.
func TestProxyCreateWithoutMode(t *testing.T) {
	client := newAuthenticatedClient(t)
	_, err := client.ProxyCreate(t.Context(), []zabbix.Proxy{{Name: "test-no-mode"}})
	if want := `the parameter "operating_mode" is missing`; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("ProxyCreate() without OperatingMode: error %v, want %q", err, want)
	}
}

// updateRaw returns an update function for runClearTests that sends the library's struct with method,
// for objects the library has no update method for.
func updateRaw[T any](api *rawAPI, method string, withID func(*T)) func(T) error {
	return func(object T) error {
		withID(&object)
		return api.try(method, object, nil)
	}
}

// TestProxyUpdateClearsFields checks that proxy.update takes the 0 and empty values of a Proxy.
func TestProxyUpdateClearsFields(t *testing.T) {
	api := newRawAPI(t)
	client := newAuthenticatedClient(t)
	hostID := clearTestHost(t, api, map[string]any{})
	timeouts := map[string]any{"custom_timeouts": 1}
	for _, name := range []string{"zabbix_agent", "simple_check", "snmp_agent", "external_check", "db_monitor", "http_agent",
		"ssh_agent", "telnet_agent", "script", "browser"} {
		timeouts["timeout_"+name] = "5s"
	}
	create := func(t *testing.T, params map[string]any) string {
		t.Helper()
		params["name"] = "test-clear-" + time.Now().Format("20060102150405.000000")
		var created struct{ ProxyIDs []string }
		api.call(t, "proxy.create", params, &created)
		t.Cleanup(func() { api.call(t, "proxy.delete", created.ProxyIDs, nil) })
		return created.ProxyIDs[0]
	}
	run := func(t *testing.T, id string, tests []clearTest[zabbix.Proxy]) {
		t.Helper()
		runClearTests(t, tests, func(t *testing.T) map[string]json.RawMessage {
			t.Helper()
			params := map[string]any{"proxyids": id, "output": "extend", "selectHosts": []string{"hostid"}}
			if client.ServerVersion().AtLeast(8, 0) {
				params["selectApm"] = "extend"
			}
			var got []map[string]json.RawMessage
			api.call(t, "proxy.get", params, &got)
			var apm map[string]json.RawMessage
			json.Unmarshal(got[0]["apm"], &apm)
			maps.Copy(got[0], apm)
			return got[0]
		}, updateRaw(api, "proxy.update", func(p *zabbix.Proxy) { p.ProxyID = id }))
	}

	t.Run("active", func(t *testing.T) {
		params := map[string]any{"operating_mode": 0, "description": "keep me?", "allowed_addresses": "192.0.2.1", "tls_accept": 4,
			"tls_issuer": "i", "tls_subject": "s", "hosts": []any{map[string]any{"hostid": hostID}}}
		maps.Copy(params, timeouts)
		if client.ServerVersion().AtLeast(8, 0) {
			params["timeout_telemetry_query"] = "5s"
		}
		id := create(t, params)
		run(t, id, []clearTest[zabbix.Proxy]{
			{"description", zabbix.Proxy{Description: new("")}, `""`},
			{"allowed_addresses", zabbix.Proxy{AllowedAddresses: new("")}, `""`},
			{"tls_issuer", zabbix.Proxy{TLSIssuer: new("")}, `""`},
			{"tls_subject", zabbix.Proxy{TLSSubject: new("")}, `""`},
			{"hosts", zabbix.Proxy{Hosts: []zabbix.Host{}}, `[]`},
			// Turning custom timeouts off also clears each timeout.
			{"custom_timeouts", zabbix.Proxy{CustomTimeouts: new(zabbix.ProxyCustomTimeoutsDisabled)}, `"0"`},
		})
		var got []map[string]string
		api.call(t, "proxy.get", map[string]any{"proxyids": id, "output": []string{"timeout_script"}}, &got)
		if got[0]["timeout_script"] != "" {
			t.Errorf("timeout_script = %q with custom timeouts disabled, want it cleared", got[0]["timeout_script"])
		}
	})
	t.Run("passive", func(t *testing.T) {
		id := create(t, map[string]any{"operating_mode": 1, "address": "192.0.2.1"})
		if err := api.try("proxy.update", zabbix.Proxy{ProxyID: id, Name: "test-renamed-" + id}, nil); err != nil {
			t.Fatal(err)
		}
		// The first check in run is that the mode is still passive after the new name.
		run(t, id, []clearTest[zabbix.Proxy]{
			{"operating_mode", zabbix.Proxy{OperatingMode: new(zabbix.ProxyOperatingModeActive)}, `"0"`},
		})
	})
	t.Run("APM", func(t *testing.T) {
		if !client.ServerVersion().AtLeast(8, 0) {
			t.Skip("needs Zabbix 8.0+")
		}
		id := create(t, map[string]any{"operating_mode": 0, "apm": map[string]any{"data_collection_status": 1, "max_messages_per_second": 5,
			"additional_resource_attributes": []any{map[string]any{"key": "a", "value": "b", "signal_type": 0}}}})
		run(t, id, []clearTest[zabbix.Proxy]{
			{"max_messages_per_second", zabbix.Proxy{APM: &zabbix.ProxyAPM{MaxMessagesPerSecond: new(0)}}, `"0"`},
			{"additional_resource_attributes", zabbix.Proxy{APM: &zabbix.ProxyAPM{AdditionalResourceAttributes: []zabbix.ProxyAPMResourceAttribute{}}}, `[]`},
			{"data_collection_status", zabbix.Proxy{APM: &zabbix.ProxyAPM{DataCollectionStatus: new(zabbix.ProxyAPMDataCollectionDisabled)}}, `"0"`},
		})
	})
}
