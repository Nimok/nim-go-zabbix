//go:build integration

package zabbix_test

import (
	"testing"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// TestItemSelectResults checks the results of the item's select parameters, and that an item with all of
// them can be passed back to ItemUpdate and ItemCreate.
func TestItemSelectResults(t *testing.T) {
	ctx := t.Context()
	client, api := newClearClient(t)
	hostID := clearTestHost(t, api, map[string]any{"interfaces": []any{
		map[string]any{"type": 1, "main": 1, "useip": 1, "ip": "127.0.0.1", "dns": "", "port": "10050"}}})
	var host []struct {
		Host       string
		Interfaces []struct{ InterfaceID string }
	}
	api.call(t, "host.get", map[string]any{"hostids": hostID, "output": []string{"host"}, "selectInterfaces": []string{"interfaceid"}}, &host)
	var valueMap struct{ ValueMapIDs []string }
	api.call(t, "valuemap.create", map[string]any{"hostid": hostID, "name": "select", "mappings": []any{map[string]any{"value": "1", "newvalue": "up"}}}, &valueMap)
	var created struct{ ItemIDs []string }
	api.call(t, "item.create", []any{
		map[string]any{"hostid": hostID, "name": "HTTP", "key_": "select.http", "type": 19, "value_type": 3, "delay": "1h",
			"interfaceid": host[0].Interfaces[0].InterfaceID, "valuemapid": valueMap.ValueMapIDs[0], "units": "B", "description": "d",
			"url": "http://127.0.0.1", "query_fields": []any{map[string]any{"name": "a", "value": "b"}}, "posts": "{}", "post_type": 2,
			"request_method": 1, "retrieve_mode": 2, "output_format": 1, "authtype": 1, "username": "u", "password": "p",
			"follow_redirects": 0, "verify_host": 1, "verify_peer": 1, "allow_traps": 1, "history": "7d", "trends": "30d",
			"tags":          []any{map[string]any{"tag": "t", "value": "v"}},
			"preprocessing": []any{map[string]any{"type": 1, "params": "2", "error_handler": 0}}},
		map[string]any{"hostid": hostID, "name": "no trigger", "key_": "select.none", "type": 2, "value_type": 3},
	}, &created)
	var trigger struct{ TriggerIDs []string }
	api.call(t, "trigger.create", map[string]any{"description": "select", "priority": 4, "status": 1,
		"expression": "last(/" + host[0].Host + "/select.http)>0"}, &trigger)

	get := func(t *testing.T, id string) zabbix.Item {
		t.Helper()
		params := zabbix.ItemGetParams{GetParams: zabbix.GetParams{Output: zabbix.SelectExtendedOutput}, ItemIDs: []string{id},
			SelectHosts: zabbix.SelectExtendedOutput, SelectTriggers: zabbix.SelectExtendedOutput,
			SelectInterfaces: zabbix.SelectExtendedOutput, SelectTags: zabbix.SelectExtendedOutput,
			SelectPreprocessing: zabbix.SelectExtendedOutput, SelectValueMap: zabbix.SelectExtendedOutput,
			SelectDiscoveryRule: zabbix.SelectExtendedOutput, SelectItemDiscovery: zabbix.SelectExtendedOutput}
		if client.ServerVersion().AtLeast(7, 4) {
			params.SelectDiscoveryData = zabbix.SelectExtendedOutput
		}
		if client.ServerVersion().AtLeast(8, 0) {
			params.SelectInheritedTags = zabbix.SelectExtendedOutput
		}
		items, err := client.ItemGet(ctx, params)
		if err != nil || len(items) != 1 {
			t.Fatalf("ItemGet() = %d items, error %v; want 1", len(items), err)
		}
		return items[0]
	}

	item := get(t, created.ItemIDs[0])
	if len(item.Hosts) != 1 || item.Hosts[0].HostID != hostID || item.Hosts[0].Host != host[0].Host {
		t.Errorf("Hosts = %+v, want host %s (%s)", item.Hosts, hostID, host[0].Host)
	}
	if len(item.Triggers) != 1 {
		t.Fatalf("Triggers = %+v, want 1", item.Triggers)
	}
	if got := item.Triggers[0]; got.TriggerID != trigger.TriggerIDs[0] || got.Description != "select" || got.Expression == "" ||
		got.Priority == nil || *got.Priority != zabbix.SeverityHigh || got.Status == nil || *got.Status != zabbix.TriggerStatusDisabled {
		t.Errorf("Triggers[0] = %+v, want trigger %s with severity high, disabled", got, trigger.TriggerIDs[0])
	}
	if triggers := get(t, created.ItemIDs[1]).Triggers; len(triggers) != 0 {
		t.Errorf("Triggers = %+v for an item without one", triggers)
	}

	counts, err := client.ItemGet(ctx, zabbix.ItemGetParams{ItemIDs: created.ItemIDs[:1], SelectTriggers: zabbix.SelectCount})
	if err != nil || len(counts) != 1 || counts[0].TriggersCount != 1 || counts[0].Triggers != nil {
		t.Errorf("ItemGet() with SelectTriggers: SelectCount = %+v, error %v; want TriggersCount 1 and no list", counts, err)
	}

	if _, err := client.ItemUpdate(ctx, []zabbix.Item{item}); err != nil {
		t.Fatalf("ItemUpdate() with the item from ItemGet: %v", err)
	}
	checkUnchanged(t, item, get(t, item.ItemID))

	clone := item
	clone.ItemID, clone.Key = "", "select.copy"
	resp, err := client.ItemCreate(ctx, []zabbix.Item{clone})
	if err != nil {
		t.Fatalf("ItemCreate() with the item from ItemGet: %v", err)
	}
	copied := get(t, resp.ItemIDs[0])
	if len(copied.Triggers) != 0 {
		t.Errorf("the copy has triggers %+v, want none", copied.Triggers)
	}
	copied.ItemID, copied.Key, copied.Triggers = item.ItemID, item.Key, item.Triggers
	checkUnchanged(t, item, copied)
}
