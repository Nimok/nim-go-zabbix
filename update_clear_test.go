//go:build integration

package zabbix_test

import (
	"encoding/json"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// These tests set a field to a non-zero value through the raw API, set it back to 0 or empty
// through the library, and read it back through the raw API. On update a missing field means
// "unchanged", so each fails if the library leaves the value out (#68, #70).

// clearTest is one field to clear. key is where the raw get result holds it.
type clearTest[T any] struct {
	key    string
	update T
	want   string // raw JSON value afterwards
}

func newClearClient(t *testing.T) (zabbix.Client, *rawAPI) {
	t.Helper()
	client, err := zabbix.NewClient(url, zabbix.WithAPIToken(token))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(t.Context()); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	return client, newRawAPI(t)
}

// runClearTests checks that each field is set, clears it with update, and checks the result.
func runClearTests[T any](t *testing.T, tests []clearTest[T], get func(*testing.T) map[string]json.RawMessage, update func(T) error) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			before := string(get(t)[tt.key])
			if before == tt.want || before == "" {
				t.Fatalf("%s is %q before the update; the test needs another value", tt.key, before)
			}
			if err := update(tt.update); err != nil {
				t.Fatalf("update error: %v", err)
			}
			if got := string(get(t)[tt.key]); got != tt.want {
				t.Errorf("%s = %s after the update, want %s (was %s)", tt.key, got, tt.want, before)
			}
		})
	}
}

func clearTestHost(t *testing.T, api *rawAPI, params map[string]any) string {
	t.Helper()
	params["host"] = "test-clear-" + time.Now().Format("20060102150405.000000")
	params["groups"] = []any{map[string]any{"groupid": "2"}}
	var resp struct{ HostIDs []string }
	api.call(t, "host.create", params, &resp)
	t.Cleanup(func() { api.call(t, "host.delete", resp.HostIDs, nil) })
	return resp.HostIDs[0]
}

func TestItemUpdateClearsFields(t *testing.T) {
	client, api := newClearClient(t)
	hostID := clearTestHost(t, api, map[string]any{"inventory_mode": 0,
		"interfaces": []any{map[string]any{"type": 3, "main": 1, "useip": 1, "ip": "127.0.0.1", "dns": "", "port": "623"}}})
	var interfaces []struct{ InterfaceID string }
	api.call(t, "hostinterface.get", map[string]any{"hostids": hostID, "output": []string{"interfaceid"}}, &interfaces)
	nameValue := []any{map[string]any{"name": "a", "value": "b"}}

	for _, item := range []struct {
		name   string
		params map[string]any
		tests  []clearTest[zabbix.Item]
	}{
		{"trapper", map[string]any{"type": 2, "value_type": 0, "description": "keep me?", "units": "B", "trapper_hosts": "192.0.2.1",
			"inventory_link": 1, "tags": []any{map[string]any{"tag": "t", "value": "v"}},
			"preprocessing": []any{map[string]any{"type": 1, "params": "2", "error_handler": 0}}},
			[]clearTest[zabbix.Item]{
				{"description", zabbix.Item{Description: new("")}, `""`},
				{"units", zabbix.Item{Units: new("")}, `""`},
				{"trapper_hosts", zabbix.Item{TrapperHosts: new("")}, `""`},
				{"inventory_link", zabbix.Item{InventoryLink: new(zabbix.ItemInventoryLinkNone)}, `"0"`},
				{"tags", zabbix.Item{Tags: []zabbix.Tag{}}, `[]`},
				{"preprocessing", zabbix.Item{Preprocessing: []zabbix.ItemPreprocessing{}}, `[]`},
			}},
		{"log", map[string]any{"type": 2, "value_type": 2, "logtimefmt": "yyyy"},
			[]clearTest[zabbix.Item]{
				{"logtimefmt", zabbix.Item{LogTimeFmt: new("")}, `""`},
			}},
		{"HTTP agent", map[string]any{"type": 19, "value_type": 4, "delay": "1h", "url": "http://127.0.0.1", "timeout": "5s",
			"query_fields": nameValue, "headers": nameValue, "posts": "{}", "post_type": 2, "request_method": 1, "retrieve_mode": 2,
			"output_format": 1, "status_codes": "200", "http_proxy": "http://proxy", "ssl_cert_file": "c", "ssl_key_file": "k",
			"ssl_key_password": "p", "authtype": 1, "username": "u", "password": "p"},
			[]clearTest[zabbix.Item]{
				{"timeout", zabbix.Item{Timeout: new("")}, `""`},
				{"query_fields", zabbix.Item{QueryFields: []zabbix.ItemNameValue{}}, `[]`},
				{"headers", zabbix.Item{Headers: []zabbix.ItemNameValue{}}, `[]`},
				{"post_type", zabbix.Item{PostType: new(zabbix.ItemPostTypeRaw)}, `"0"`},
				{"posts", zabbix.Item{Posts: new("")}, `""`}, // may only be empty for raw data
				{"request_method", zabbix.Item{RequestMethod: new(zabbix.ItemRequestMethodGET)}, `"0"`},
				{"retrieve_mode", zabbix.Item{RetrieveMode: new(zabbix.ItemRetrieveModeBody)}, `"0"`},
				{"output_format", zabbix.Item{OutputFormat: new(zabbix.ItemOutputFormatRaw)}, `"0"`},
				{"status_codes", zabbix.Item{StatusCodes: new("")}, `""`},
				{"http_proxy", zabbix.Item{HTTPProxy: new("")}, `""`},
				{"ssl_cert_file", zabbix.Item{SSLCertFile: new("")}, `""`},
				{"ssl_key_file", zabbix.Item{SSLKeyFile: new("")}, `""`},
				{"ssl_key_password", zabbix.Item{SSLKeyPassword: new("")}, `""`},
				{"username", zabbix.Item{Username: new("")}, `""`},
				{"password", zabbix.Item{Password: new("")}, `""`},
				{"authtype", zabbix.Item{AuthType: new(zabbix.ItemHTTPAuthNone)}, `"0"`},
			}},
		// ipmi.get is the only key that may have no sensor.
		{"IPMI", map[string]any{"key_": "ipmi.get", "type": 12, "value_type": 4, "delay": "1h", "ipmi_sensor": "s", "interfaceid": interfaces[0].InterfaceID},
			[]clearTest[zabbix.Item]{
				{"ipmi_sensor", zabbix.Item{IPMISensor: new("")}, `""`},
			}},
		{"script", map[string]any{"type": 21, "value_type": 4, "delay": "1h", "params": "return 1", "parameters": nameValue},
			[]clearTest[zabbix.Item]{
				{"parameters", zabbix.Item{Parameters: []zabbix.ItemNameValue{}}, `[]`},
			}},
	} {
		t.Run(item.name, func(t *testing.T) {
			item.params["hostid"], item.params["name"] = hostID, item.name
			if item.params["key_"] == nil {
				item.params["key_"] = "clear[" + item.name + "]"
			}
			var created struct{ ItemIDs []string }
			api.call(t, "item.create", item.params, &created)
			runClearTests(t, item.tests, func(t *testing.T) map[string]json.RawMessage {
				t.Helper()
				var got []map[string]json.RawMessage
				api.call(t, "item.get", map[string]any{"itemids": created.ItemIDs, "output": "extend",
					"selectTags": "extend", "selectPreprocessing": "extend"}, &got)
				return got[0]
			}, func(i zabbix.Item) error {
				i.ItemID = created.ItemIDs[0]
				_, err := client.ItemUpdate(t.Context(), []zabbix.Item{i})
				return err
			})
		})
	}
}

func TestHostUpdateClearsFields(t *testing.T) {
	client, api := newClearClient(t)
	hostID := clearTestHost(t, api, map[string]any{
		"description": "keep me?", "ipmi_username": "u", "ipmi_password": "p",
		"tls_connect": 4, "tls_accept": 4, "tls_issuer": "i", "tls_subject": "s",
		"tags":       []any{map[string]any{"tag": "t", "value": "v"}},
		"macros":     []any{map[string]any{"macro": "{$A}", "value": "1"}},
		"interfaces": []any{map[string]any{"type": 1, "main": 1, "useip": 1, "ip": "127.0.0.1", "dns": "", "port": "10050"}},
	})
	template := api.createTemplate(t, map[string]any{"host": "test-clear-template-" + hostID, "groups": []any{map[string]any{"groupid": "1"}}})
	api.call(t, "host.update", map[string]any{"hostid": hostID, "templates": []any{map[string]any{"templateid": template}}}, nil)

	runClearTests(t, []clearTest[zabbix.Host]{
		{"description", zabbix.Host{Description: new("")}, `""`},
		{"ipmi_username", zabbix.Host{IPMIUsername: new("")}, `""`},
		{"ipmi_password", zabbix.Host{IPMIPassword: new("")}, `""`},
		{"tls_issuer", zabbix.Host{TLSIssuer: new("")}, `""`},
		{"tls_subject", zabbix.Host{TLSSubject: new("")}, `""`},
		{"tags", zabbix.Host{Tags: []zabbix.Tag{}}, `[]`},
		{"macros", zabbix.Host{Macros: []zabbix.Macro{}}, `[]`},
		{"parentTemplates", zabbix.Host{Templates: []zabbix.Template{}}, `[]`},
		{"interfaces", zabbix.Host{Interfaces: []zabbix.HostInterface{}}, `[]`},
	}, func(t *testing.T) map[string]json.RawMessage {
		t.Helper()
		var got []map[string]json.RawMessage
		api.call(t, "host.get", map[string]any{"hostids": hostID, "output": "extend", "selectTags": "extend", "selectMacros": "extend",
			"selectInterfaces": "extend", "selectParentTemplates": []string{"templateid"}}, &got)
		return got[0]
	}, func(h zabbix.Host) error {
		h.HostID = hostID
		_, err := client.HostUpdate(t.Context(), []zabbix.Host{h})
		return err
	})
}

func TestHostUpdateClearsInventory(t *testing.T) {
	client, api := newClearClient(t)
	hostID := clearTestHost(t, api, map[string]any{"inventory_mode": 0,
		"inventory": map[string]any{"macaddress_a": "a", "macaddress_b": "b"}})
	runClearTests(t, []clearTest[zabbix.Inventory]{
		{"macaddress_a", zabbix.Inventory{MACAddressA: new("")}, `""`},
		{"macaddress_b", zabbix.Inventory{MACAddressB: new("")}, `""`},
	}, func(t *testing.T) map[string]json.RawMessage {
		t.Helper()
		var got []struct{ Inventory map[string]json.RawMessage }
		api.call(t, "host.get", map[string]any{"hostids": hostID, "selectInventory": "extend"}, &got)
		return got[0].Inventory
	}, func(i zabbix.Inventory) error {
		_, err := client.HostUpdate(t.Context(), []zabbix.Host{{HostID: hostID, Inventory: &i}})
		return err
	})
}

// TestDisableInventoryOfFetchedHost disables the inventory of a host from HostGet, whose Inventory has
// only empty properties. The server rejects any inventory property for a disabled inventory.
func TestDisableInventoryOfFetchedHost(t *testing.T) {
	client, api := newClearClient(t)
	hostID := clearTestHost(t, api, map[string]any{"inventory_mode": 0})
	get := func() zabbix.Host {
		t.Helper()
		hosts, err := client.HostGet(t.Context(), zabbix.HostGetParams{HostIDs: []string{hostID}, SelectInventory: zabbix.SelectExtendedOutput,
			GetParams: zabbix.GetParams{Output: []string{"hostid", "host", "inventory_mode"}}})
		if err != nil || len(hosts) != 1 {
			t.Fatalf("HostGet() = %d hosts, error %v; want 1", len(hosts), err)
		}
		return hosts[0]
	}

	host := get()
	if host.Inventory == nil {
		t.Fatal("HostGet() returned no inventory; the test needs one")
	}
	host.InventoryMode = new(zabbix.InventoryDisabled)
	if _, err := client.HostUpdate(t.Context(), []zabbix.Host{host}); err != nil {
		t.Fatalf("HostUpdate() disabling the inventory: %v", err)
	}
	if mode := get().InventoryMode; mode == nil || *mode != zabbix.InventoryDisabled {
		t.Errorf("inventory mode = %v, want %d (disabled)", deref(mode), zabbix.InventoryDisabled)
	}

	host.HostID, host.Host = "", host.Host+"-copy"
	host.Groups = []zabbix.HostGroup{{GroupID: "2"}}
	created, err := client.HostCreate(t.Context(), []zabbix.Host{host})
	if err != nil {
		t.Fatalf("HostCreate() with a disabled inventory: %v", err)
	}
	t.Cleanup(func() { api.call(t, "host.delete", created.HostIDs, nil) })
	if host.Inventory == nil {
		t.Error("HostCreate() changed the caller's host")
	}

	// A property with a value is a mistake the server should report.
	host.HostID, host.Inventory = hostID, &zabbix.Inventory{MACAddressA: new("a")}
	if _, err := client.HostUpdate(t.Context(), []zabbix.Host{host}); err == nil {
		t.Error("HostUpdate() with a disabled inventory and a property set: no error, want the server's")
	}
}

// TestHostUpdateDowngradesSNMPv3 changes an SNMPv3 interface the way the README describes: with the
// interface from HostInterfaceGet. The server merges the details, so a field left out keeps its value.
func TestHostUpdateDowngradesSNMPv3(t *testing.T) {
	client, api := newClearClient(t)
	hostID := clearTestHost(t, api, map[string]any{"interfaces": []any{map[string]any{
		"type": 2, "main": 1, "useip": 1, "ip": "127.0.0.1", "dns": "", "port": "161",
		"details": map[string]any{"version": 3, "securityname": "sn", "securitylevel": 2, "authpassphrase": "authpass1",
			"privpassphrase": "privpass1", "authprotocol": 3, "privprotocol": 3, "contextname": "cn"},
	}}})
	type set = func(*zabbix.InterfaceDetails)
	runClearTests(t, []clearTest[set]{
		{"contextname", func(d *zabbix.InterfaceDetails) { d.ContextName = new("") }, `""`},
		{"authprotocol", func(d *zabbix.InterfaceDetails) { d.AuthProtocol = new(zabbix.AuthProtocolMD5) }, `"0"`},
		{"privprotocol", func(d *zabbix.InterfaceDetails) { d.PrivProtocol = new(zabbix.PrivProtocolDES) }, `"0"`},
		{"authpassphrase", func(d *zabbix.InterfaceDetails) { d.AuthPassphrase = new("") }, `""`},
		{"privpassphrase", func(d *zabbix.InterfaceDetails) { d.PrivPassphrase = new("") }, `""`},
		{"securityname", func(d *zabbix.InterfaceDetails) { d.SecurityName = new("") }, `""`},
		{"securitylevel", func(d *zabbix.InterfaceDetails) { d.SecurityLevel = new(zabbix.SecurityLevelNoAuthNoPriv) }, `"0"`},
	}, func(t *testing.T) map[string]json.RawMessage {
		t.Helper()
		var got []struct{ Details map[string]json.RawMessage }
		api.call(t, "hostinterface.get", map[string]any{"hostids": hostID, "output": "extend"}, &got)
		return got[0].Details
	}, func(change set) error {
		interfaces, err := client.HostInterfaceGet(t.Context(), zabbix.HostInterfaceGetParams{
			GetParams: zabbix.GetParams{Output: zabbix.SelectExtendedOutput}, HostIDs: []string{hostID}})
		if err != nil {
			return err
		}
		change(&interfaces[0].Details)
		_, err = client.HostUpdate(t.Context(), []zabbix.Host{{HostID: hostID, Interfaces: interfaces}})
		return err
	})
}

func TestMaintenanceUpdateClearsFields(t *testing.T) {
	client, api := newClearClient(t)
	hostID := clearTestHost(t, api, map[string]any{})
	create := func(t *testing.T, params map[string]any) string {
		t.Helper()
		now := time.Now().Unix()
		params["name"] = "test-clear-" + time.Now().Format("20060102150405.000000")
		params["active_since"], params["active_till"] = now, now+3600
		params["timeperiods"] = []any{map[string]any{"period": 3600}}
		params["hosts"], params["groups"] = []any{map[string]any{"hostid": hostID}}, []any{map[string]any{"groupid": "2"}}
		var resp struct{ MaintenanceIDs []string }
		api.call(t, "maintenance.create", params, &resp)
		t.Cleanup(func() { api.call(t, "maintenance.delete", resp.MaintenanceIDs, nil) })
		return resp.MaintenanceIDs[0]
	}
	run := func(t *testing.T, id string, tests []clearTest[zabbix.Maintenance]) {
		t.Helper()
		runClearTests(t, tests, func(t *testing.T) map[string]json.RawMessage {
			t.Helper()
			params := map[string]any{"maintenanceids": id, "output": "extend", "selectTags": "extend",
				"selectHosts": []string{"hostid"}, "selectHostGroups": []string{"groupid"}}
			if client.ServerVersion().AtLeast(8, 0) {
				params["selectTriggers"], params["selectEventNames"] = []string{"triggerid"}, "extend"
			}
			var got []map[string]json.RawMessage
			api.call(t, "maintenance.get", params, &got)
			return got[0]
		}, func(m zabbix.Maintenance) error {
			m.MaintenanceID = id
			_, err := client.MaintenanceUpdate(t.Context(), []zabbix.Maintenance{m})
			return err
		})
	}

	tag := []any{map[string]any{"tag": "a", "operator": 2, "value": "x"}}
	t.Run("with data", func(t *testing.T) {
		run(t, create(t, map[string]any{"description": "keep me?", "tags_evaltype": 2, "tags": tag}), []clearTest[zabbix.Maintenance]{
			{"description", zabbix.Maintenance{Description: new("")}, `""`},
			{"tags_evaltype", zabbix.Maintenance{TagsEvalType: new(zabbix.MaintenanceTagsEvalTypeAndOr)}, `"0"`},
			{"tags", zabbix.Maintenance{Tags: []zabbix.MaintenanceProblemTag{}}, `[]`},
			{"hosts", zabbix.Maintenance{Hosts: []zabbix.HostRef{}}, `[]`}, // the group is still a target
		})
	})
	t.Run("no data", func(t *testing.T) {
		run(t, create(t, map[string]any{"maintenance_type": 1}), []clearTest[zabbix.Maintenance]{
			{"maintenance_type", zabbix.Maintenance{MaintenanceType: new(zabbix.MaintenanceTypeWithData)}, `"0"`},
			{"hostgroups", zabbix.Maintenance{HostGroups: []zabbix.HostGroupRef{}}, `[]`}, // the host is still a target
		})
	})
	t.Run("triggers and event names", func(t *testing.T) {
		if !client.ServerVersion().AtLeast(8, 0) {
			t.Skip("needs Zabbix 8.0+")
		}
		var triggers []struct{ TriggerID string }
		api.call(t, "trigger.get", map[string]any{"hostids": "10084", "output": []string{"triggerid"}, "limit": 1}, &triggers)
		run(t, create(t, map[string]any{"triggers": []any{map[string]any{"triggerid": triggers[0].TriggerID}},
			"event_names": []any{map[string]any{"value": "x"}}}), []clearTest[zabbix.Maintenance]{
			{"triggers", zabbix.Maintenance{Triggers: []zabbix.TriggerRef{}}, `[]`},
			{"event_names", zabbix.Maintenance{EventNames: []zabbix.MaintenanceEventName{}}, `[]`},
		})
	})
}
