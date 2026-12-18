package zabbix

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// countSelects lists every select parameter the library offers for which the server returns a
// count when it's SelectCount (checked on Zabbix 7.0 and 8.0; the discoveryRules ones need 7.4+).
var countSelects = []struct {
	params any    // Get parameter type that offers the select
	sel    string // JSON name of the select parameter
	result any    // result type
	key    string // key the server returns the count under
}{
	{HostGetParameters{}, "selectDiscoveries", Host{}, "discoveries"},
	{HostGetParameters{}, "selectDiscoveryRules", Host{}, "discoveryRules"},
	{HostGetParameters{}, "selectGraphs", Host{}, "graphs"},
	{HostGetParameters{}, "selectHttpTests", Host{}, "httpTests"},
	{HostGetParameters{}, "selectInterfaces", Host{}, "interfaces"},
	{HostGetParameters{}, "selectItems", Host{}, "items"},
	{HostGetParameters{}, "selectParentTemplates", Host{}, "parentTemplates"},
	{HostGetParameters{}, "selectTriggers", Host{}, "triggers"},
	{TemplateGetParameters{}, "selectDashboards", Template{}, "dashboards"},
	{TemplateGetParameters{}, "selectDiscoveries", Template{}, "discoveries"},
	{TemplateGetParameters{}, "selectDiscoveryRules", Template{}, "discoveryRules"},
	{TemplateGetParameters{}, "selectGraphs", Template{}, "graphs"},
	{TemplateGetParameters{}, "selectHosts", Template{}, "hosts"},
	{TemplateGetParameters{}, "selectHttpTests", Template{}, "httpTests"},
	{TemplateGetParameters{}, "selectItems", Template{}, "items"},
	{TemplateGetParameters{}, "selectParentTemplates", Template{}, "parentTemplates"},
	{TemplateGetParameters{}, "selectTemplates", Template{}, "templates"},
	{TemplateGetParameters{}, "selectTriggers", Template{}, "triggers"},
	{HostGroupGetParameters{}, "selectHosts", HostGroup{}, "hosts"},
	{HostInterfaceGetParams{}, "selectItems", HostInterface{}, "items"},
	{ItemGetParams{}, "selectTriggers", Item{}, "triggers"},
	{ProxyGetParameters{}, "selectAssignedHosts", Proxy{}, "assignedHosts"},
	{ProxyGetParameters{}, "selectHosts", Proxy{}, "hosts"},
}

// TestCountFieldsCoverCountSelects checks that every select that can return a count has a
// count field to receive it, and that every count field belongs to such a select.
func TestCountFieldsCoverCountSelects(t *testing.T) {
	want := map[reflect.Type][]string{}
	for _, c := range countSelects {
		pt, rt := reflect.TypeOf(c.params), reflect.TypeOf(c.result)
		if !slices.Contains(jsonNames(pt), c.sel) {
			t.Errorf("%s has no %s", pt.Name(), c.sel)
		}
		want[rt] = append(want[rt], c.key)

		f, ok := fieldByCountTag(rt, c.key)
		if !ok {
			t.Errorf("%s has no count field for %s (count:%q)", rt.Name(), c.sel, c.key)
			continue
		}
		if f.Type.Kind() != reflect.Int || f.Tag.Get("json") != "-" {
			t.Errorf("%s.%s must be an int tagged json:\"-\"", rt.Name(), f.Name)
		}
	}

	for rt, keys := range want {
		for i := 0; i < rt.NumField(); i++ {
			if key := rt.Field(i).Tag.Get("count"); key != "" && !slices.Contains(keys, key) {
				t.Errorf("%s.%s counts %q, which no select in countSelects returns", rt.Name(), rt.Field(i).Name, key)
			}
		}
	}
}

func fieldByCountTag(t reflect.Type, key string) (reflect.StructField, bool) {
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Tag.Get("count") == key {
			return t.Field(i), true
		}
	}
	return reflect.StructField{}, false
}

// TestSelectCountDecoding checks the decoding of counts against a canned host.get response:
// a count for a list field (which failed to decode before) and for a relation without one,
// next to an object whose list came back as a list.
func TestSelectCountDecoding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":[
			{"hostid":"1","interfaces":"2","items":"126"},
			{"hostid":"2","interfaces":[{"interfaceid":"5"}]}
		]}`))
	}))
	t.Cleanup(srv.Close)

	client, err := NewClient(srv.URL, WithAPIToken("token"))
	if err != nil {
		t.Fatal(err)
	}
	hosts, err := client.HostGet(context.Background(), HostGetParameters{SelectInterfaces: SelectCount, GetParameters: GetParameters{SelectItems: SelectCount}})
	if err != nil {
		t.Fatalf("HostGet() error: %v", err)
	}
	if len(hosts) != 2 {
		t.Fatalf("HostGet() returned %d hosts, want 2", len(hosts))
	}

	if h := hosts[0]; h.HostID != "1" || h.InterfacesCount != 2 || h.ItemsCount != 126 || h.Interfaces != nil {
		t.Errorf("host 1 = {HostID:%q InterfacesCount:%d ItemsCount:%d Interfaces:%v}, want {1 2 126 []}",
			h.HostID, h.InterfacesCount, h.ItemsCount, h.Interfaces)
	}
	if h := hosts[1]; h.InterfacesCount != 0 || len(h.Interfaces) != 1 || h.Interfaces[0].InterfaceID != "5" {
		t.Errorf("host 2 = {InterfacesCount:%d Interfaces:%+v}, want the list with interface 5 and no count", h.InterfacesCount, h.Interfaces)
	}

	// Count fields are read-only: passing a result back to create or update must not send them.
	sent, err := json.Marshal(hosts[0])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sent), "Count") || strings.Contains(string(sent), `"items"`) {
		t.Errorf("marshalled host sends a count: %s", sent)
	}
}
