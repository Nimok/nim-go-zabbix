//go:build integration

package zabbix_test

import (
	"context"
	"reflect"
	"testing"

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

	params := zabbix.ProxyCreateParameters{
		Proxy: zabbix.Proxy{
			Name:          proxyName,
			OperatingMode: 0,
		},
	}

	createResp, err := client.ProxyCreate(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	filter := make(map[string]any, 0)
	filter["name"] = proxyName

	proxies, err := client.ProxyGet(ctx, zabbix.ProxyGetParameters{
		GetParameters: zabbix.GetParameters{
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

	params := zabbix.ProxyCreateParameters{
		Proxy: zabbix.Proxy{
			Name:          "my-proxy",
			OperatingMode: 0,
		},
	}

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
	params := zabbix.ProxyCreateParameters{
		Proxy: zabbix.Proxy{
			Name:          "my-proxy",
			OperatingMode: 0,
		},
	}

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

	createResp, err := client.ProxyCreate(ctx, zabbix.ProxyCreateParameters{
		Proxy: zabbix.Proxy{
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
		},
	})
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
			GetParameters: zabbix.GetParameters{Output: "extend"},
			ProxyIDs:      createResp.ProxyIDs,
			SelectApm:     selectApm,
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
