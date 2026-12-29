//go:build integration

package zabbix_test

import (
	"context"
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
		OperatingMode: 0,
	}}

	createResp, err := client.ProxyCreate(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	filter := make(map[string]any, 0)
	filter["name"] = proxyName

	proxies, err := client.ProxyGet(ctx, zabbix.ProxyGetParameters{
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
		OperatingMode: 0,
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
		OperatingMode: 0,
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
		OperatingMode: 0,
		// On 8.0 custom timeouts require timeout_telemetry_query along with the others.
		CustomTimeouts:        1,
		TimeoutZabbixAgent:    "3s",
		TimeoutSimpleCheck:    "3s",
		TimeoutSnmpAgent:      "3s",
		TimeoutExternalCheck:  "3s",
		TimeoutDbMonitor:      "3s",
		TimeoutHttpAgent:      "3s",
		TimeoutSshAgent:       "3s",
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

	get := func(selectApm any) zabbix.Proxy {
		t.Helper()
		proxies, err := client.ProxyGet(ctx, zabbix.ProxyGetParameters{
			GetParams: zabbix.GetParams{Output: "extend"},
			ProxyIDs:  createResp.ProxyIDs,
			SelectApm: selectApm,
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
		t.Fatal("APM not returned with SelectApm")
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
		t.Errorf("APM = %+v without SelectApm, want nil", p.APM)
	}
}

func TestProxyCreateSeveral(t *testing.T) {
	client := newAuthenticatedClient(t)
	api := newRawAPI(t)
	suffix := time.Now().Format("20060102150405.000000")
	first, second := "test-batch-z-"+suffix, "test-batch-a-"+suffix // names not in ID order
	created, err := client.ProxyCreate(t.Context(), []zabbix.Proxy{{Name: first}, {Name: second}})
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
	if _, err := client.ProxyCreate(t.Context(), []zabbix.Proxy{{Name: valid}, {}}); err == nil || !strings.Contains(err.Error(), `"/2"`) {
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
		proxies, err := client.ProxyGet(t.Context(), zabbix.ProxyGetParameters{ProxyIDs: []string{id},
			GetParams: zabbix.GetParams{Output: zabbix.SelectExtendedOutput}, SelectHosts: zabbix.SelectExtendedOutput,
			SelectAssignedHosts: zabbix.SelectExtendedOutput})
		if err != nil || len(proxies) != 1 {
			t.Fatalf("ProxyGet() = %d proxies, error %v; want 1", len(proxies), err)
		}
		return proxies[0]
	}

	original := get(create(zabbix.Proxy{Name: name, Hosts: []zabbix.Host{{HostID: hostID}}}))
	if len(original.Hosts) != 1 || original.Hosts[0].HostID != hostID || original.Hosts[0].Host == "" {
		t.Fatalf("Hosts = %+v, want host %s with its name", original.Hosts, hostID)
	}
	copied := original
	copied.ProxyID, copied.Name = "", name+"-copy"
	if hosts := get(create(copied)).Hosts; len(hosts) != 1 || hosts[0].HostID != hostID {
		t.Errorf("Hosts of the copy = %+v, want host %s", hosts, hostID)
	}
}
