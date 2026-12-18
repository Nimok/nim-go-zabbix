package zabbix_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// TestSelectCount sets every count-capable select to SelectCount and checks each count field
// against the length of the same relation fetched as a list through the raw API.
func TestSelectCount(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	defer client.Logout(ctx)
	api := newRawAPI(t)

	// The server's own host has interfaces, items, triggers, graphs, templates and a group.
	// A proxy monitoring one host gives the proxy counts something to count.
	const serverHost = "10084"
	suffix := time.Now().Format("20060102150405.000000")
	proxyResp, err := client.ProxyCreate(ctx, zabbix.ProxyCreateParameters{Proxy: zabbix.Proxy{Name: "test-select-count-" + suffix}})
	if err != nil {
		t.Fatalf("ProxyCreate() error: %v", err)
	}
	proxyID := proxyResp.ProxyIDs[0]
	defer client.ProxyDelete(ctx, proxyResp.ProxyIDs)
	hostResp, err := client.HostCreate(ctx, []zabbix.Host{{
		Host: "test-select-count-" + suffix, Groups: []zabbix.HostGroup{{GroupID: "2"}},
		MonitoredBy: new(zabbix.MonitoredByProxy), ProxyID: proxyID,
	}})
	if err != nil {
		t.Fatalf("HostCreate() error: %v", err)
	}
	defer client.HostDelete(ctx, hostResp.HostIDs)

	var server []struct {
		ParentTemplates []struct{ TemplateID string } `json:"parentTemplates"`
		HostGroups      []struct{ GroupID string }    `json:"hostgroups"`
	}
	api.call(t, "host.get", map[string]any{"hostids": serverHost, "output": []string{"hostid"},
		"selectParentTemplates": []string{"templateid"}, "selectHostGroups": []string{"groupid"}}, &server)
	var templateIDs, groupIDs []string
	for _, p := range server[0].ParentTemplates {
		templateIDs = append(templateIDs, p.TemplateID)
	}
	for _, g := range server[0].HostGroups {
		groupIDs = append(groupIDs, g.GroupID)
	}

	type count struct{ field, sel, key string } // count field, select parameter, list key
	tests := []struct {
		name   string
		method string         // for the raw list request
		filter map[string]any // selects the objects, in both requests
		idKey  string         // ID key in the raw result
		idName string         // ID field in the library result
		counts []count
		get    func() (any, error) // library request with every select set to SelectCount
		want   map[string]int      // exact counts for some objects: "<id>/<field>"
	}{
		{"Host", "host.get", map[string]any{"hostids": []string{serverHost, hostResp.HostIDs[0]}}, "hostid", "HostID",
			[]count{{"DiscoveriesCount", "selectDiscoveries", "discoveries"}, {"DiscoveryRulesCount", "selectDiscoveryRules", "discoveryRules"},
				{"GraphsCount", "selectGraphs", "graphs"}, {"HttpTestsCount", "selectHttpTests", "httpTests"},
				{"InterfacesCount", "selectInterfaces", "interfaces"}, {"ItemsCount", "selectItems", "items"},
				{"ParentTemplatesCount", "selectParentTemplates", "parentTemplates"}, {"TriggersCount", "selectTriggers", "triggers"}},
			func() (any, error) {
				return client.HostGet(ctx, zabbix.HostGetParameters{
					GetParameters:     zabbix.GetParameters{SelectItems: zabbix.SelectCount, SelectTriggers: zabbix.SelectCount},
					HostIDs:           []string{serverHost, hostResp.HostIDs[0]},
					SelectDiscoveries: zabbix.SelectCount, SelectDiscoveryRules: zabbix.SelectCount, SelectGraphs: zabbix.SelectCount,
					SelectHttpTests: zabbix.SelectCount, SelectInterfaces: zabbix.SelectCount, SelectParentTemplates: zabbix.SelectCount,
				})
			}, map[string]int{serverHost + "/InterfacesCount": 1, hostResp.HostIDs[0] + "/ItemsCount": 0}},
		{"Template", "template.get", map[string]any{"templateids": templateIDs}, "templateid", "TemplateID",
			[]count{{"DashboardsCount", "selectDashboards", "dashboards"}, {"DiscoveriesCount", "selectDiscoveries", "discoveries"},
				{"DiscoveryRulesCount", "selectDiscoveryRules", "discoveryRules"}, {"GraphsCount", "selectGraphs", "graphs"},
				{"HostsCount", "selectHosts", "hosts"}, {"HttpTestsCount", "selectHttpTests", "httpTests"},
				{"ItemsCount", "selectItems", "items"}, {"ParentTemplatesCount", "selectParentTemplates", "parentTemplates"},
				{"TemplatesCount", "selectTemplates", "templates"}, {"TriggersCount", "selectTriggers", "triggers"}},
			func() (any, error) {
				return client.TemplateGet(ctx, zabbix.TemplateGetParameters{
					TemplateIDs:      templateIDs,
					SelectDashboards: zabbix.SelectCount, SelectDiscoveries: zabbix.SelectCount, SelectDiscoveryRules: zabbix.SelectCount,
					SelectGraphs: zabbix.SelectCount, SelectHosts: zabbix.SelectCount, SelectHttpTests: zabbix.SelectCount,
					SelectItems: zabbix.SelectCount, SelectParentTemplates: zabbix.SelectCount, SelectTemplates: zabbix.SelectCount,
					SelectTriggers: zabbix.SelectCount,
				})
			}, nil},
		{"HostGroup", "hostgroup.get", map[string]any{"groupids": groupIDs}, "groupid", "GroupID",
			[]count{{"HostsCount", "selectHosts", "hosts"}},
			func() (any, error) {
				return client.HostgroupGet(ctx, zabbix.HostGroupGetParameters{GroupIDs: groupIDs, SelectHosts: zabbix.SelectCount})
			}, nil},
		{"HostInterface", "hostinterface.get", map[string]any{"hostids": []string{serverHost}}, "interfaceid", "InterfaceID",
			[]count{{"ItemsCount", "selectItems", "items"}},
			func() (any, error) {
				return client.HostInterfaceGet(ctx, zabbix.HostInterfaceGetParams{
					GetParameters: zabbix.GetParameters{SelectItems: zabbix.SelectCount}, HostIDs: []string{serverHost}})
			}, nil},
		{"Item", "item.get", map[string]any{"hostids": []string{serverHost}}, "itemid", "ItemID",
			[]count{{"TriggersCount", "selectTriggers", "triggers"}},
			func() (any, error) {
				return client.ItemGet(ctx, zabbix.ItemGetParams{
					GetParameters: zabbix.GetParameters{SelectTriggers: zabbix.SelectCount}, HostIDs: []string{serverHost}})
			}, nil},
		{"Proxy", "proxy.get", map[string]any{"proxyids": []string{proxyID}}, "proxyid", "ProxyID",
			[]count{{"AssignedHostsCount", "selectAssignedHosts", "assignedHosts"}, {"HostsCount", "selectHosts", "hosts"}},
			func() (any, error) {
				return client.ProxyGet(ctx, zabbix.ProxyGetParameters{
					ProxyIDs: []string{proxyID}, SelectAssignedHosts: zabbix.SelectCount, SelectHosts: zabbix.SelectCount})
			}, map[string]int{proxyID + "/HostsCount": 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The lists, as the raw API returns them.
			params := map[string]any{"output": []string{tt.idKey}}
			for k, v := range tt.filter {
				params[k] = v
			}
			for _, c := range tt.counts {
				params[c.sel] = "extend"
			}
			var raw []map[string]json.RawMessage
			api.call(t, tt.method, params, &raw)
			lists := map[string]map[string]int{} // id -> key -> list length
			for _, obj := range raw {
				var id string
				json.Unmarshal(obj[tt.idKey], &id)
				lists[id] = map[string]int{}
				for _, c := range tt.counts {
					var list []json.RawMessage
					json.Unmarshal(obj[c.key], &list) // absent (select unsupported on this version) leaves 0
					lists[id][c.key] = len(list)
				}
			}

			result, err := tt.get()
			if err != nil {
				t.Fatalf("%s with SelectCount: %v", tt.name, err)
			}
			objects := reflect.ValueOf(result)
			if objects.Len() != len(raw) || len(raw) == 0 {
				t.Fatalf("library returned %d objects, raw API %d; want the same, at least 1", objects.Len(), len(raw))
			}
			nonZero := 0
			for i := 0; i < objects.Len(); i++ {
				obj := objects.Index(i)
				id := obj.FieldByName(tt.idName).String()
				for _, c := range tt.counts {
					got := int(obj.FieldByName(c.field).Int())
					if want := lists[id][c.key]; got != want {
						t.Errorf("%s %s: %s = %d, but %s returned %d", tt.name, id, c.field, got, c.sel, want)
					}
					if exact, ok := tt.want[id+"/"+c.field]; ok && got != exact {
						t.Errorf("%s %s: %s = %d, want %d", tt.name, id, c.field, got, exact)
					}
					if got > 0 {
						nonZero++
					}
				}
			}
			if nonZero == 0 {
				t.Errorf("%s: every count is 0; the check proves nothing", tt.name)
			}
		})
	}
}
