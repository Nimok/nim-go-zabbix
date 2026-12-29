package zabbix

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestTemplateAndProxySelectsHaveResultFields checks that every select parameter has a field that
// receives its result.
func TestTemplateAndProxySelectsHaveResultFields(t *testing.T) {
	for _, tt := range []struct{ params, result any }{
		{TemplateGetParams{}, Template{}},
		{ProxyGetParams{}, Proxy{}},
	} {
		params := reflect.TypeOf(tt.params)
		fields := jsonNames(reflect.TypeOf(tt.result))
		for _, param := range jsonNames(params) {
			key, ok := strings.CutPrefix(param, "select")
			if !ok {
				continue
			}
			if !slices.ContainsFunc(fields, func(field string) bool { return strings.EqualFold(field, key) }) {
				t.Errorf("%s has %s, but %T has no field for its result", params.Name(), param, tt.result)
			}
		}
	}
}

// TestTemplateAndProxyGetDecodeSelects checks the decoding of each select's result. The responses are
// shortened ones of Zabbix 8.0.
func TestTemplateAndProxyGetDecodeSelects(t *testing.T) {
	responses := map[string]string{
		"template.get": `[{"templateid":"1",
			"tags":[{"tag":"a","value":"b"}],
			"macros":[{"hostmacroid":"5","macro":"{$S}","type":"1","description":"","config":{"type":"0","options":[]}}],
			"templategroups":[{"groupid":"1","name":"Templates","uuid":"7d"}],
			"parentTemplates":[{"templateid":"2","host":"parent","link_type":"0"}],
			"templates":[{"templateid":"3","host":"child"}],
			"hosts":[{"hostid":"4","host":"h","inventory_mode":"-1"}],
			"items":[{"itemid":"6","key_":"k","query":[],"headers":[]}],
			"triggers":[{"triggerid":"7","priority":"4","status":"0","value":"0"}],
			"graphs":[{"graphid":"8","name":"g"}],
			"httpTests":[{"httptestid":"9","name":"w","status":"1","headers":[]}],
			"dashboards":[{"dashboardid":"10","name":"d","templateid":"1","display_period":"30","auto_start":"1","uuid":"de"}],
			"valuemaps":[{"valuemapid":"11","name":"vm","mappings":[{"type":"5","value":"","newvalue":"x"}]}]},
			{"templateid":"2","hosts":"3","items":"2","templates":"1","parentTemplates":"4","triggers":"5","graphs":"6","httpTests":"7","dashboards":"8"}]`,
		"proxy.get": `[{"proxyid":"1","hosts":[{"hostid":"4","host":"h"}],"assignedHosts":[{"hostid":"5","host":"i"}]},
			{"proxyid":"2","hosts":"3","assignedHosts":"2"}]`,
	}
	client := cannedClient(t, responses)

	templates, err := client.TemplateGet(t.Context(), TemplateGetParams{})
	if err != nil {
		t.Fatal(err)
	}
	want := Template{
		TemplateID:      "1",
		Tags:            []Tag{{Tag: "a", Value: "b"}},
		Macros:          []Macro{{HostMacroID: "5", Macro: "{$S}", Type: new(MacroTypeSecret), Description: new("")}},
		TemplateGroups:  []TemplateGroup{{GroupID: "1", Name: "Templates", UUID: "7d"}},
		ParentTemplates: []Template{{TemplateID: "2", Host: "parent"}},
		ChildTemplates:  []Template{{TemplateID: "3", Host: "child"}},
		Hosts:           templates[0].Hosts, // the types of other objects are checked by ID below
		Items:           templates[0].Items,
		Triggers:        []Trigger{{TriggerID: "7", Priority: new(SeverityHigh), Status: new(TriggerStatusEnabled)}},
		Graphs:          []Graph{{GraphID: "8", Name: "g"}},
		HTTPTests:       []HTTPTest{{HTTPTestID: "9", Name: "w", Status: new(HTTPTestStatusDisabled)}},
		Dashboards:      []TemplateDashboard{{DashboardID: "10", TemplateID: "1", Name: "d", DisplayPeriod: 30, AutoStart: new(TemplateDashboardAutoStartEnabled), UUID: "de"}},
		ValueMaps:       []ValueMap{{ValueMapID: "11", Name: "vm", Mappings: []ValueMapMapping{{Type: ValueMapMappingDefault, NewValue: "x"}}}},
	}
	if got := templates[0]; !reflect.DeepEqual(got, want) {
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(want)
		t.Errorf("template = %s\nwant %s", gotJSON, wantJSON)
	}
	if got := templates[0]; len(got.Hosts) != 1 || got.Hosts[0].Host != "h" || len(got.Items) != 1 || got.Items[0].Key != "k" {
		t.Errorf("Hosts = %+v, Items = %+v; want host h and item k", got.Hosts, got.Items)
	}
	want = Template{TemplateID: "2", HostsCount: 3, ItemsCount: 2, ChildTemplatesCount: 1, ParentTemplatesCount: 4,
		TriggersCount: 5, GraphsCount: 6, HTTPTestsCount: 7, DashboardsCount: 8}
	if !reflect.DeepEqual(templates[1], want) {
		t.Errorf("template with counts = %+v\nwant %+v", templates[1], want)
	}

	proxies, err := client.ProxyGet(t.Context(), ProxyGetParams{})
	if err != nil {
		t.Fatal(err)
	}
	if p := proxies[0]; len(p.Hosts) != 1 || p.Hosts[0].Host != "h" || len(p.AssignedHosts) != 1 || p.AssignedHosts[0].Host != "i" {
		t.Errorf("proxy hosts = %+v, assigned %+v; want h and i", p.Hosts, p.AssignedHosts)
	}
	if want := (Proxy{ProxyID: "2", HostsCount: 3, AssignedHostsCount: 2}); !reflect.DeepEqual(proxies[1], want) {
		t.Errorf("proxy with counts = %+v, want %+v", proxies[1], want)
	}
}

// cannedClient returns a client of a server that answers each method with the given result.
func cannedClient(t *testing.T, results map[string]string) Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Method string }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":` + results[request.Method] + `}`))
	}))
	t.Cleanup(srv.Close)
	client, err := NewClient(srv.URL, WithAPIToken("token"))
	if err != nil {
		t.Fatal(err)
	}
	return client
}
