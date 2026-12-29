//go:build integration

package zabbix_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// TestGetThenUpdateRoundTrip passes objects from the Get methods straight back to Update, and items
// and maintenances also to Create, as when copying them. Get fills every field the server returns,
// including empty and 0 ones, and the server must accept them.
func TestGetThenUpdateRoundTrip(t *testing.T) {
	ctx := t.Context()
	client, err := zabbix.NewClient(url, zabbix.WithAPIToken(token))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(ctx); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	api := newRawAPI(t)
	suffix := time.Now().Format("20060102150405.000000")
	extend := zabbix.GetParams{Output: zabbix.SelectExtendedOutput}

	iface := func(typ int, port string) map[string]any {
		return map[string]any{"type": typ, "main": 1, "useip": 1, "ip": "127.0.0.1", "dns": "", "port": port}
	}
	snmp := iface(2, "161")
	snmp["details"] = map[string]any{"version": 2, "community": "public"}
	hostWith := func(name string) map[string]any {
		return map[string]any{"host": name, "groups": []any{map[string]any{"groupid": "2"}},
			"macros":     []any{map[string]any{"macro": "{$PLAIN}", "value": "v", "description": "d"}, map[string]any{"macro": "{$SECRET}", "value": "s", "type": 1}},
			"interfaces": []any{iface(1, "10050"), snmp, iface(3, "623"), iface(4, "12345")}}
	}
	var host struct{ HostIDs []string }
	api.call(t, "host.create", []any{hostWith("test-round-trip-" + suffix), hostWith("test-round-trip-copy-" + suffix)}, &host)
	hostID, cloneHostID := host.HostIDs[0], host.HostIDs[1]
	t.Cleanup(func() { api.call(t, "host.delete", host.HostIDs, nil) })

	getHost := func(t *testing.T, id string) zabbix.Host {
		t.Helper()
		hosts, err := client.HostGet(ctx, zabbix.HostGetParams{GetParams: extend, HostIDs: []string{id},
			SelectInterfaces: zabbix.SelectExtendedOutput, SelectMacros: zabbix.SelectExtendedOutput})
		if err != nil || len(hosts) != 1 {
			t.Fatalf("HostGet() = %d hosts, error %v; want 1", len(hosts), err)
		}
		return hosts[0]
	}
	t.Run("Host", func(t *testing.T) {
		before := getHost(t, hostID)
		if len(before.Macros) != 2 {
			t.Fatalf("HostGet() returned %d macros, want 2", len(before.Macros))
		}
		if _, err := client.HostUpdate(ctx, []zabbix.Host{before}); err != nil {
			t.Fatalf("HostUpdate() with the host from HostGet: %v", err)
		}
		checkUnchanged(t, before, getHost(t, hostID))
	})

	interfaceIDs, cloneInterfaceIDs := map[zabbix.InterfaceType]string{}, map[zabbix.InterfaceType]string{}
	interfaceTypes := map[string]zabbix.InterfaceType{}
	for _, i := range getHost(t, hostID).Interfaces {
		interfaceIDs[i.Type], interfaceTypes[i.InterfaceID] = i.InterfaceID, i.Type
	}
	for _, i := range getHost(t, cloneHostID).Interfaces {
		cloneInterfaceIDs[i.Type] = i.InterfaceID
	}
	type itemCase struct {
		name   string
		key    string
		params map[string]any
	}
	toNumber := []any{map[string]any{"type": 1, "params": "2", "error_handler": 0}}      // custom multiplier
	push := map[string][]string{"with a value": {"1", "2"}, "not supported": {"1", "x"}} // by name; x is not a number
	items := []itemCase{
		{"agent", "agent.ping", map[string]any{"type": 0, "value_type": 3, "delay": "1h", "interfaceid": interfaceIDs[1]}},
		{"trapper", "round.trapper", map[string]any{"type": 2, "value_type": 4, "preprocessing": []any{
			map[string]any{"type": 12, "params": "$.a", "error_handler": 2, "error_handler_params": ""}, // on error, set the value to empty
			map[string]any{"type": 5, "params": "(.*)\n\\1", "error_handler": 3, "error_handler_params": "no match"},
			map[string]any{"type": 20, "params": "10"}, // takes no error handler
		}}},
		{"Prometheus to JSON", "round.prometheus", map[string]any{"type": 2, "value_type": 4, "preprocessing": []any{
			map[string]any{"type": 23, "params": "", "error_handler": 0}, // no pattern: all metrics
		}}},
		{"simple check", "net.tcp.service[ssh]", map[string]any{"type": 3, "value_type": 3, "delay": "1h", "interfaceid": interfaceIDs[1]}},
		{"calculated", "round.calculated", map[string]any{"type": 15, "value_type": 0, "delay": "1h", "params": "1+1"}},
		{"HTTP agent", "round.http", map[string]any{"type": 19, "value_type": 4, "delay": "1h", "url": "http://127.0.0.1"}},
		{"SNMP", "round.snmp", map[string]any{"type": 20, "value_type": 4, "delay": "1h", "snmp_oid": "1.3.6.1.2.1.1.1.0", "interfaceid": interfaceIDs[2]}},
		{"IPMI", "round.ipmi", map[string]any{"type": 12, "value_type": 0, "delay": "1h", "ipmi_sensor": "x", "interfaceid": interfaceIDs[3]}},
		{"JMX", `jmx["java.lang:type=Memory","x"]`, map[string]any{"type": 16, "value_type": 0, "delay": "1h", "interfaceid": interfaceIDs[4],
			"jmx_endpoint": "service:jmx:rmi:///jndi/rmi://127.0.0.1:9999/custom"}},
		{"log", "round.log", map[string]any{"type": 2, "value_type": 2, "logtimefmt": "yyyy-MM-dd"}},
		{"SSH", "ssh.run[x]", map[string]any{"type": 13, "value_type": 4, "delay": "1h", "username": "u", "params": "ls", "interfaceid": interfaceIDs[1]}},
		{"with a value", "round.value", map[string]any{"type": 2, "value_type": 0, "preprocessing": toNumber}},
		{"not supported", "round.notsupported", map[string]any{"type": 2, "value_type": 0, "preprocessing": toNumber}},
		{"script", "round.script", map[string]any{"type": 21, "value_type": 4, "delay": "1h", "params": "return 1"}},
	}
	if client.ServerVersion().AtLeast(8, 0) {
		empty := map[string]any{"column": "MetricName", "operator": 0, "value": ""}
		exists := map[string]any{"column": "Attributes", "attribute_key": "route", "operator": 12}
		emptyA, existsB := maps.Clone(empty), maps.Clone(exists)
		emptyA["formulaid"], existsB["formulaid"] = "A", "B"
		for name, filter := range map[string]map[string]any{
			"telemetry":                {"evaltype": 0, "conditions": []any{empty, exists}},
			"telemetry custom formula": {"evaltype": 3, "formula": "A or B", "conditions": []any{emptyA, existsB}},
		} {
			items = append(items, itemCase{name, fmt.Sprintf("round.telemetry[%s]", name), map[string]any{
				"type": 24, "value_type": 4, "delay": "1m", "time_shift": "0", "lookback_limit": "1h", "granularity": "1m",
				"query": map[string]any{"signal_type": 1, "metric_point_type": 1, "columns": []any{}, "filter": filter,
					"aggregated_columns": []any{map[string]any{"function": 4, "alias": "n"}}},
			}})
		}
	}
	for _, tt := range items {
		t.Run("Item/"+tt.name, func(t *testing.T) {
			tt.params["hostid"], tt.params["name"], tt.params["key_"] = hostID, tt.name, tt.key
			var item struct{ ItemIDs []string }
			api.call(t, "item.create", tt.params, &item)
			get := func() zabbix.Item {
				t.Helper()
				got, err := client.ItemGet(ctx, zabbix.ItemGetParams{GetParams: extend, ItemIDs: item.ItemIDs,
					SelectTags: zabbix.SelectExtendedOutput, SelectPreprocessing: zabbix.SelectExtendedOutput,
					SelectInterfaces: zabbix.SelectExtendedOutput})
				if err != nil || len(got) != 1 {
					t.Fatalf("ItemGet() = %d items, error %v; want 1", len(got), err)
				}
				return got[0]
			}
			before := get()
			if push[tt.name] != nil {
				values := []zabbix.HistoryPushValue{}
				for _, v := range push[tt.name] {
					values = append(values, zabbix.HistoryPushValue{ItemID: before.ItemID, Value: v})
				}
				pushTestHistory(t, ctx, client, values)
				received := func(i zabbix.Item) bool {
					if tt.name == "not supported" {
						return i.LastClock != 0 && i.State == zabbix.ItemStateNotSupported && i.Error != ""
					}
					return i.LastClock != 0 && i.PrevValue == "2"
				}
				for deadline := time.Now().Add(30 * time.Second); !received(before); before = get() {
					if time.Now().After(deadline) {
						t.Fatalf("the server did not process the values within 30s: state %d, last value %q", before.State, before.LastValue)
					}
					time.Sleep(200 * time.Millisecond)
				}
			}
			if before.InterfaceID != "0" && len(before.Interfaces) != 1 {
				t.Fatalf("ItemGet() returned %d interfaces, want 1", len(before.Interfaces))
			}
			if _, err := client.ItemUpdate(ctx, []zabbix.Item{before}); err != nil {
				t.Fatalf("ItemUpdate() with the item from ItemGet: %v", err)
			}
			checkUnchanged(t, before, get())

			clone := before
			clone.ItemID, clone.HostID = "", cloneHostID
			clone.InterfaceID = cloneInterfaceIDs[interfaceTypes[before.InterfaceID]]
			created, err := client.ItemCreate(ctx, []zabbix.Item{clone})
			if err != nil {
				t.Fatalf("ItemCreate() with the item from ItemGet: %v", err)
			}
			// The raw items also show settings that zabbix.Item has no field for.
			raw := func(id string) map[string]any {
				var got []map[string]any
				api.call(t, "item.get", map[string]any{"itemids": id, "output": "extend", "selectTags": "extend", "selectPreprocessing": "extend"}, &got)
				for _, key := range []string{"itemid", "hostid", "interfaceid", "state", "error", "lastclock", "lastns", "lastvalue", "prevvalue"} {
					delete(got[0], key)
				}
				return got[0]
			}
			if original, copied := raw(before.ItemID), raw(created.ItemIDs[0]); !reflect.DeepEqual(original, copied) {
				t.Errorf("the copy differs\noriginal: %v\ncopy:     %v", original, copied)
			}
		})
	}

	monthly := map[string]any{"timeperiod_type": 4, "period": 3600, "start_time": 3600, "month": 3}
	monthlyOnDay, monthlyOnWeekday := maps.Clone(monthly), maps.Clone(monthly)
	monthlyOnDay["day"] = 5
	monthlyOnWeekday["every"], monthlyOnWeekday["dayofweek"] = 5, 5
	periods := []any{
		map[string]any{"period": 3600}, // one-time, the default type
		map[string]any{"timeperiod_type": 2, "period": 3600, "start_time": 3600, "every": 2},
		map[string]any{"timeperiod_type": 3, "period": 3600, "start_time": 3600, "every": 2, "dayofweek": 5},
		monthlyOnDay, monthlyOnWeekday,
	}
	for typ, name := range []string{"with data", "no data"} {
		t.Run("Maintenance/"+name, func(t *testing.T) {
			now := time.Now().Unix()
			var m struct{ MaintenanceIDs []string }
			api.call(t, "maintenance.create", map[string]any{
				"name": fmt.Sprintf("test-round-trip-%d-%s", typ, suffix), "maintenance_type": typ,
				"active_since": now, "active_till": now + 3600, "hosts": []any{map[string]any{"hostid": hostID}},
				"groups":      []any{map[string]any{"groupid": "2"}},
				"timeperiods": periods,
			}, &m)
			t.Cleanup(func() { api.call(t, "maintenance.delete", m.MaintenanceIDs, nil) })
			get := func(ids []string) zabbix.Maintenance {
				t.Helper()
				params := zabbix.MaintenanceGetParams{GetParams: extend, MaintenanceIDs: ids,
					SelectHosts: []string{"hostid"}, SelectHostGroups: zabbix.SelectExtendedOutput,
					SelectTags: zabbix.SelectExtendedOutput, SelectTimePeriods: zabbix.SelectExtendedOutput}
				if client.ServerVersion().AtLeast(8, 0) {
					params.SelectTriggers, params.SelectEventNames = []string{"triggerid"}, zabbix.SelectExtendedOutput
				}
				got, err := client.MaintenanceGet(ctx, params)
				if err != nil || len(got) != 1 {
					t.Fatalf("MaintenanceGet() error %v, or not exactly 1 maintenance", err)
				}
				return got[0]
			}
			before := get(m.MaintenanceIDs)
			if len(before.TimePeriods) != len(periods) || len(before.HostGroups) != 1 {
				t.Fatalf("MaintenanceGet() returned %d time periods and %d host groups, want %d and 1",
					len(before.TimePeriods), len(before.HostGroups), len(periods))
			}
			update := before
			if _, err := client.MaintenanceUpdate(ctx, []zabbix.Maintenance{update}); err != nil {
				t.Fatalf("MaintenanceUpdate() with the maintenance from MaintenanceGet: %v", err)
			}
			checkUnchanged(t, before, get(m.MaintenanceIDs))

			clone := update
			clone.MaintenanceID, clone.Name = "", before.Name+" copy"
			created, err := client.MaintenanceCreate(ctx, []zabbix.Maintenance{clone})
			if err != nil {
				t.Fatalf("MaintenanceCreate() with the maintenance from MaintenanceGet: %v", err)
			}
			t.Cleanup(func() { api.call(t, "maintenance.delete", created.MaintenanceIDs, nil) })
			copied := get(created.MaintenanceIDs)
			copied.MaintenanceID, copied.Name = before.MaintenanceID, before.Name
			checkUnchanged(t, before, copied)
		})
	}
}

// checkUnchanged compares two library structs and reports the fields that differ, as JSON, or in Go
// syntax if the JSON is the same because a MarshalJSON method leaves the difference out.
func checkUnchanged(t *testing.T, before, after any) {
	t.Helper()
	b, a := reflect.ValueOf(before), reflect.ValueOf(after)
	for i := range b.NumField() {
		if reflect.DeepEqual(b.Field(i).Interface(), a.Field(i).Interface()) {
			continue
		}
		bText, _ := json.Marshal(b.Field(i).Interface())
		aText, _ := json.Marshal(a.Field(i).Interface())
		if string(bText) == string(aText) {
			bText = fmt.Appendf(nil, "%+v", reflect.Indirect(b.Field(i)))
			aText = fmt.Appendf(nil, "%+v", reflect.Indirect(a.Field(i)))
		}
		t.Errorf("%s changed\nbefore: %s\nafter:  %s", b.Type().Field(i).Name, bText, aText)
	}
}
