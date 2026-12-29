//go:build integration

package zabbix_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

func TestTemplateGet(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}

	// Authenticate
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("Initial auth failed:", err)
	}

	filter := make(map[string]any, 0)
	filter["host"] = "Zabbix server health"

	template, err := client.TemplateGet(ctx, zabbix.TemplateGetParams{
		GetParams: zabbix.GetParams{
			Filter: filter,
			Output: "extend",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(template) == 0 {
		t.Fatal("No template found")
	}

	if template[0].Host != "Zabbix server health" {
		t.Fatal("Template host does not match")
	}

}

// TestTemplateGetSelects checks that each select parameter returns its objects.
func TestTemplateGetSelects(t *testing.T) {
	client := newAuthenticatedClient(t)
	api := newRawAPI(t)
	suffix := time.Now().Format("20060102150405.000000")
	create := func(kind string, linked ...string) string {
		params := map[string]any{"host": "test-selects-" + kind + "-" + suffix, "groups": []any{map[string]any{"groupid": "1"}}}
		var templates []any
		for _, id := range linked {
			templates = append(templates, map[string]any{"templateid": id})
		}
		if templates != nil {
			params["templates"] = templates
		}
		params["tags"] = []any{map[string]any{"tag": "kind", "value": kind}}
		params["macros"] = []any{map[string]any{"macro": "{$KIND}", "value": kind}}
		return api.createTemplate(t, params)
	}
	parentID := create("parent")
	id := create("main", parentID)
	childID := create("child", id)
	hostID := clearTestHost(t, api, map[string]any{"templates": []any{map[string]any{"templateid": id}}})

	createObject := func(method, idKey string, params map[string]any) string {
		t.Helper()
		var result map[string][]string
		api.call(t, method, params, &result)
		return result[idKey][0]
	}
	itemID := createObject("item.create", "itemids", map[string]any{"hostid": id, "name": "i", "key_": "k", "type": 2, "value_type": 3})
	triggerID := createObject("trigger.create", "triggerids", map[string]any{"description": "t", "priority": 4, "expression": "last(/test-selects-main-" + suffix + "/k)>5"})
	graphID := createObject("graph.create", "graphids", map[string]any{"name": "g", "width": 900, "height": 200,
		"gitems": []any{map[string]any{"itemid": itemID, "color": "00AA00"}}})
	webID := createObject("httptest.create", "httptestids", map[string]any{"name": "w", "hostid": id,
		"steps": []any{map[string]any{"name": "s", "url": "http://127.0.0.1", "no": 1}}})
	dashboardID := createObject("templatedashboard.create", "dashboardids", map[string]any{"templateid": id, "name": "d",
		"display_period": 60, "auto_start": 0, "pages": []any{map[string]any{"widgets": []any{}}}})
	valueMapID := createObject("valuemap.create", "valuemapids", map[string]any{"hostid": id, "name": "vm",
		"mappings": []any{map[string]any{"value": "1", "newvalue": "up"}}})

	templates, err := client.TemplateGet(t.Context(), zabbix.TemplateGetParams{
		TemplateIDs: []string{id}, GetParams: zabbix.GetParams{Output: []string{"templateid"}},
		SelectTags: zabbix.SelectExtendedOutput, SelectMacros: zabbix.SelectExtendedOutput,
		SelectTemplateGroups: zabbix.SelectExtendedOutput, SelectParentTemplates: zabbix.SelectExtendedOutput,
		SelectTemplates: zabbix.SelectExtendedOutput, SelectHosts: zabbix.SelectExtendedOutput,
		SelectItems: zabbix.SelectExtendedOutput, SelectTriggers: zabbix.SelectExtendedOutput,
		SelectGraphs: zabbix.SelectExtendedOutput, SelectHTTPTests: zabbix.SelectExtendedOutput,
		SelectDashboards: zabbix.SelectExtendedOutput, SelectValueMaps: zabbix.SelectExtendedOutput,
	})
	if err != nil || len(templates) != 1 {
		t.Fatalf("TemplateGet() = %d templates, error %v; want 1", len(templates), err)
	}
	got := templates[0]
	if len(got.Macros) == 1 {
		got.Macros[0].HostMacroID = "" // not known here
	}
	if len(got.Dashboards) == 1 && len(got.TemplateGroups) == 1 {
		got.Dashboards[0].UUID, got.TemplateGroups[0].UUID = "", ""
	}
	ids := func(list any, field string) []string {
		var ids []string
		for i := range reflect.ValueOf(list).Len() {
			ids = append(ids, reflect.ValueOf(list).Index(i).FieldByName(field).String())
		}
		return ids
	}
	for _, tt := range []struct {
		sel       string
		got, want any
	}{
		{"SelectTags", got.Tags, []zabbix.Tag{{Tag: "kind", Value: "main"}}},
		{"SelectMacros", got.Macros, []zabbix.Macro{{Macro: "{$KIND}", Value: new("main"), Type: new(zabbix.MacroTypeText), Description: new("")}}},
		{"SelectTemplateGroups", got.TemplateGroups, []zabbix.TemplateGroup{{GroupID: "1", Name: "Templates"}}},
		{"SelectParentTemplates", ids(got.ParentTemplates, "TemplateID"), []string{parentID}},
		{"SelectTemplates", ids(got.ChildTemplates, "TemplateID"), []string{childID}},
		{"SelectHosts", ids(got.Hosts, "HostID"), []string{hostID}},
		{"SelectItems", ids(got.Items, "ItemID"), []string{itemID}},
		{"SelectTriggers", ids(got.Triggers, "TriggerID"), []string{triggerID}},
		{"SelectGraphs", got.Graphs, []zabbix.Graph{{GraphID: graphID, Name: "g"}}},
		{"SelectHTTPTests", got.HTTPTests, []zabbix.HTTPTest{{HTTPTestID: webID, HostID: id, Name: "w", Delay: "1m", Status: new(zabbix.HTTPTestStatusEnabled)}}},
		{"SelectDashboards", got.Dashboards, []zabbix.TemplateDashboard{{DashboardID: dashboardID, TemplateID: id, Name: "d", DisplayPeriod: 60, AutoStart: new(zabbix.TemplateDashboardAutoStartDisabled)}}},
		{"SelectValueMaps", got.ValueMaps, []zabbix.ItemValueMap{{ValueMapID: valueMapID, Name: "vm", Mappings: []zabbix.ItemValueMapMapping{{Value: "1", NewValue: "up"}}}}},
	} {
		if !reflect.DeepEqual(tt.got, tt.want) {
			t.Errorf("%s: got %+v, want %+v", tt.sel, tt.got, tt.want)
		}
	}
	if name := got.ParentTemplates[0].Host; name != "test-selects-parent-"+suffix {
		t.Errorf("name of the parent template = %q", name)
	}
}

// TestTemplateUpdateClearsFields checks that template.update takes the empty values of a Template.
func TestTemplateUpdateClearsFields(t *testing.T) {
	api := newRawAPI(t)
	id := api.createTemplate(t, map[string]any{"host": "test-clear-" + time.Now().Format("20060102150405.000000"),
		"groups": []any{map[string]any{"groupid": "1"}}, "description": "keep me?", "vendor_name": "v", "vendor_version": "1",
		"tags": []any{map[string]any{"tag": "a"}}, "macros": []any{map[string]any{"macro": "{$A}", "value": "1"}}})
	runClearTests(t, []clearTest[zabbix.Template]{
		{"description", zabbix.Template{Description: new("")}, `""`},
		{"vendor_name", zabbix.Template{VendorName: new(""), VendorVersion: new("")}, `""`}, // only both or neither
		{"tags", zabbix.Template{Tags: []zabbix.Tag{}}, `[]`},
		{"macros", zabbix.Template{Macros: []zabbix.Macro{}}, `[]`},
	}, func(t *testing.T) map[string]json.RawMessage {
		t.Helper()
		var got []map[string]json.RawMessage
		api.call(t, "template.get", map[string]any{"templateids": id, "selectTags": "extend", "selectMacros": "extend"}, &got)
		return got[0]
	}, updateRaw(api, "template.update", func(template *zabbix.Template) { template.TemplateID = id }))
}
