//go:build integration

package zabbix_test

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// selectHost is a host with one of everything the select parameters return.
type selectHost struct {
	ID, Name, TemplateID, ItemID, TriggerID, GraphID, HTTPTestID, InterfaceID string
}

func createSelectHost(t *testing.T, api *rawAPI) selectHost {
	t.Helper()
	h := selectHost{Name: "test-select-" + time.Now().Format("20060102150405.000000")}
	h.TemplateID = api.createTemplate(t, map[string]any{"host": h.Name + "-template", "groups": []any{map[string]any{"groupid": "1"}}})
	var ids struct {
		HostIDs, ItemIDs, TriggerIDs, GraphIDs, HTTPTestIDs []string
	}
	api.call(t, "host.create", map[string]any{
		"host": h.Name, "groups": []any{map[string]any{"groupid": "2"}},
		"templates":  []any{map[string]any{"templateid": h.TemplateID}},
		"tags":       []any{map[string]any{"tag": "team", "value": "net"}},
		"interfaces": []any{map[string]any{"type": 1, "main": 1, "useip": 1, "ip": "127.0.0.1", "dns": "", "port": "10050"}},
	}, &ids)
	h.ID = ids.HostIDs[0]
	t.Cleanup(func() { api.call(t, "host.delete", []string{h.ID}, nil) })
	var interfaces []struct{ InterfaceID string }
	api.call(t, "hostinterface.get", map[string]any{"hostids": h.ID}, &interfaces)
	h.InterfaceID = interfaces[0].InterfaceID

	api.call(t, "item.create", map[string]any{"hostid": h.ID, "name": "ping", "key_": "agent.ping", "type": 0, "value_type": 3,
		"delay": "1h", "interfaceid": h.InterfaceID}, &ids)
	h.ItemID = ids.ItemIDs[0]
	api.call(t, "trigger.create", map[string]any{"description": "no ping", "expression": "last(/" + h.Name + "/agent.ping)=0", "priority": 4}, &ids)
	h.TriggerID = ids.TriggerIDs[0]
	api.call(t, "graph.create", map[string]any{"name": "pings", "width": 900, "height": 200,
		"gitems": []any{map[string]any{"itemid": h.ItemID, "color": "00AA00"}}}, &ids)
	h.GraphID = ids.GraphIDs[0]
	api.call(t, "httptest.create", map[string]any{"name": "site", "hostid": h.ID, "delay": "1h", "status": 1,
		"steps": []any{map[string]any{"name": "home", "url": "http://127.0.0.1", "no": 1}}}, &ids)
	h.HTTPTestID = ids.HTTPTestIDs[0]
	return h
}

// getSelectHost fetches the host with every select parameter that works on all supported versions.
func getSelectHost(t *testing.T, client zabbix.Client, id string) zabbix.Host {
	t.Helper()
	const all = zabbix.SelectExtendedOutput
	params := zabbix.HostGetParameters{
		GetParams: zabbix.GetParams{Output: all}, HostIDs: []string{id},
		SelectDiscoveries: all, SelectGraphs: all, SelectHostDiscovery: all, SelectHostGroups: all, SelectHttpTests: all,
		SelectInterfaces: all, SelectInventory: all, SelectItems: all, SelectMacros: all, SelectParentTemplates: all,
		SelectTags: all, SelectTriggers: all,
	}
	if client.ServerVersion().AtLeast(7, 4) {
		params.SelectDiscoveryData, params.SelectDiscoveryRules = all, all
	}
	hosts, err := client.HostGet(t.Context(), params)
	if err != nil || len(hosts) != 1 {
		t.Fatalf("HostGet() = %d hosts, error %v; want 1", len(hosts), err)
	}
	return hosts[0]
}

func TestHostSelects(t *testing.T) {
	client, api := newClearClient(t)
	want := createSelectHost(t, api)

	h := getSelectHost(t, client, want.ID)
	if len(h.ParentTemplates) != 1 || h.ParentTemplates[0].TemplateID != want.TemplateID || h.ParentTemplates[0].Name != want.Name+"-template" {
		t.Errorf("ParentTemplates = %+v, want template %s", h.ParentTemplates, want.TemplateID)
	}
	if h.Templates != nil {
		t.Errorf("Templates = %+v, want nil: the linked templates are in ParentTemplates", h.Templates)
	}
	if !slices.Equal(h.Tags, []zabbix.Tag{{Tag: "team", Value: "net"}}) {
		t.Errorf("Tags = %+v, want team: net", h.Tags)
	}
	// The web scenario adds items of its own.
	i := slices.IndexFunc(h.Items, func(i zabbix.Item) bool { return i.ItemID == want.ItemID })
	if i < 0 || h.Items[i].Key != "agent.ping" || h.Items[i].HostID != want.ID {
		t.Errorf("Items = %+v, want item %s with key agent.ping", h.Items, want.ItemID)
	}
	if len(h.Triggers) != 1 || h.Triggers[0].TriggerID != want.TriggerID || h.Triggers[0].Description != "no ping" ||
		h.Triggers[0].Priority == nil || *h.Triggers[0].Priority != zabbix.SeverityHigh {
		t.Errorf("Triggers = %+v, want trigger %s with severity high", h.Triggers, want.TriggerID)
	}
	if !slices.Equal(h.Graphs, []zabbix.Graph{{GraphID: want.GraphID, Name: "pings"}}) {
		t.Errorf("Graphs = %+v, want graph %s", h.Graphs, want.GraphID)
	}
	if len(h.HttpTests) != 1 || h.HttpTests[0].HTTPTestID != want.HTTPTestID || h.HttpTests[0].HostID != want.ID || h.HttpTests[0].Name != "site" ||
		h.HttpTests[0].Delay != "1h" || h.HttpTests[0].Status == nil || *h.HttpTests[0].Status != zabbix.HTTPTestStatusDisabled {
		t.Errorf("HttpTests = %+v, want disabled web scenario %s", h.HttpTests, want.HTTPTestID)
	}

	groups, err := client.HostgroupGet(t.Context(), zabbix.HostGroupGetParameters{HostIDs: []string{want.ID}, SelectHosts: []string{"hostid", "host"}})
	if err != nil || len(groups) != 1 {
		t.Fatalf("HostgroupGet() = %+v, error %v; want 1 group", groups, err)
	}
	if !slices.ContainsFunc(groups[0].Hosts, func(h zabbix.Host) bool { return h.HostID == want.ID && h.Host == want.Name }) {
		t.Errorf("HostGroup.Hosts = %+v, want one to be host %s", groups[0].Hosts, want.ID)
	}

	interfaces, err := client.HostInterfaceGet(t.Context(), zabbix.HostInterfaceGetParams{HostIDs: []string{want.ID},
		SelectHosts: zabbix.SelectExtendedOutput, SelectItems: zabbix.SelectExtendedOutput})
	if err != nil || len(interfaces) != 1 {
		t.Fatalf("HostInterfaceGet() = %+v, error %v; want 1 interface", interfaces, err)
	}
	if hosts := interfaces[0].Hosts; len(hosts) != 1 || hosts[0].HostID != want.ID || hosts[0].Host != want.Name {
		t.Errorf("HostInterface.Hosts = %+v, want host %s", hosts, want.ID)
	}
	if items := interfaces[0].Items; len(items) != 1 || items[0].ItemID != want.ItemID || items[0].Key != "agent.ping" {
		t.Errorf("HostInterface.Items = %+v, want item %s", items, want.ItemID)
	}
}

// TestHostSelectsOfServerHost decodes the lists of a host with real data and checks that none is cut
// short, by comparing them with the counts.
func TestHostSelectsOfServerHost(t *testing.T) {
	client, _ := newClearClient(t)
	h := getSelectHost(t, client, "10084")
	counts, err := client.HostGet(t.Context(), zabbix.HostGetParameters{HostIDs: []string{"10084"}, SelectGraphs: zabbix.SelectCount,
		SelectItems: zabbix.SelectCount, SelectParentTemplates: zabbix.SelectCount, SelectTriggers: zabbix.SelectCount})
	if err != nil || len(counts) != 1 {
		t.Fatalf("HostGet() = %d hosts, error %v; want 1", len(counts), err)
	}
	c := counts[0]
	if c.Graphs != nil || c.Items != nil || c.ParentTemplates != nil || c.Triggers != nil {
		t.Error("HostGet() with SelectCount filled a list, want only the counts")
	}
	for _, tt := range []struct {
		name      string
		got, want int
	}{
		{"Graphs", len(h.Graphs), c.GraphsCount}, {"Items", len(h.Items), c.ItemsCount},
		{"ParentTemplates", len(h.ParentTemplates), c.ParentTemplatesCount}, {"Triggers", len(h.Triggers), c.TriggersCount},
	} {
		if tt.got != tt.want || tt.got == 0 {
			t.Errorf("%s has %d entries, its count is %d; want the same, at least 1", tt.name, tt.got, tt.want)
		}
	}
}

// TestFetchedHostWithSelectsPassedBack passes a host fetched with every select parameter to each write
// method. Only the server's own copy is compared, through the raw API.
func TestFetchedHostWithSelectsPassedBack(t *testing.T) {
	client, api := newClearClient(t)
	ctx := t.Context()
	want := createSelectHost(t, api)
	raw := func(id string) string {
		t.Helper()
		var got []json.RawMessage
		api.call(t, "host.get", map[string]any{"hostids": id, "output": "extend", "selectTags": "extend", "selectMacros": "extend",
			"selectInterfaces": "extend", "selectInventory": "extend", "selectHostGroups": []string{"groupid"}, "selectParentTemplates": []string{"templateid"},
			"selectItems": []string{"itemid", "key_"}, "selectTriggers": []string{"triggerid"}, "selectGraphs": []string{"graphid"},
			"selectHttpTests": []string{"httptestid"}}, &got)
		return string(got[0])
	}

	before := raw(want.ID)
	host := getSelectHost(t, client, want.ID)
	if _, err := client.HostUpdate(ctx, []zabbix.Host{host}); err != nil {
		t.Fatalf("HostUpdate() with the host from HostGet: %v", err)
	}
	if after := raw(want.ID); after != before {
		t.Errorf("HostUpdate() changed the host\nbefore: %s\nafter:  %s", before, after)
	}

	host.Groups, host.Templates = host.HostGroups, host.ParentTemplates
	if _, err := client.HostUpdate(ctx, []zabbix.Host{host}); err != nil {
		t.Fatalf("HostUpdate() with the fetched groups and templates: %v", err)
	}
	if after := raw(want.ID); after != before {
		t.Errorf("HostUpdate() with the fetched groups and templates changed the host\nbefore: %s\nafter:  %s", before, after)
	}

	host.Host, host.Name = want.Name+"-copy", want.Name+"-copy"
	created, err := client.HostCreate(ctx, []zabbix.Host{host})
	if err != nil {
		t.Fatalf("HostCreate() with the host from HostGet: %v", err)
	}
	t.Cleanup(func() { api.call(t, "host.delete", created.HostIDs, nil) })
	copied := getSelectHost(t, client, created.HostIDs[0])
	if len(copied.ParentTemplates) != 1 || copied.ParentTemplates[0].TemplateID != want.TemplateID ||
		len(copied.HostGroups) != 1 || copied.HostGroups[0].GroupID != "2" || !slices.Equal(copied.Tags, host.Tags) {
		t.Errorf("the copy has templates %+v, groups %+v and tags %+v, want those of the original", copied.ParentTemplates, copied.HostGroups, copied.Tags)
	}

	if _, err := client.HostUpdate(ctx, []zabbix.Host{{HostID: copied.HostID, Templates: []zabbix.Template{}}}); err != nil {
		t.Fatalf("HostUpdate() unlinking the templates: %v", err)
	}
	hosts, err := client.HostGet(ctx, zabbix.HostGetParameters{GetParams: zabbix.GetParams{Output: []string{"hostid"}},
		HostIDs: created.HostIDs, SelectItems: zabbix.SelectExtendedOutput, SelectParentTemplates: zabbix.SelectExtendedOutput})
	if err != nil || len(hosts) != 1 || len(hosts[0].ParentTemplates) != 0 {
		t.Fatalf("HostGet() = %+v, error %v; want 1 host without templates", hosts, err)
	}
	templates, err := client.TemplateGet(ctx, zabbix.TemplateGetParameters{GetParams: zabbix.GetParams{Output: zabbix.SelectExtendedOutput}, TemplateIDs: []string{want.TemplateID}})
	if err != nil {
		t.Fatalf("TemplateGet() error: %v", err)
	}
	groups, err := client.HostgroupGet(ctx, zabbix.HostGroupGetParameters{GetParams: zabbix.GetParams{Output: zabbix.SelectExtendedOutput},
		GroupIDs: []string{"4"}, SelectHosts: zabbix.SelectExtendedOutput})
	if err != nil {
		t.Fatalf("HostgroupGet() error: %v", err)
	}
	if _, err := client.HostMassAdd(ctx, zabbix.HostMassAddParams{Hosts: hosts, Templates: templates, Groups: groups}); err != nil {
		t.Fatalf("HostMassAdd() with a fetched host, template and group: %v", err)
	}
	if h := getSelectHost(t, client, copied.HostID); len(h.ParentTemplates) != 1 || len(h.HostGroups) != 2 {
		t.Errorf("after HostMassAdd() the host has templates %+v and groups %+v, want 1 and 2", h.ParentTemplates, h.HostGroups)
	}
}

// TestDiscoveredHostPassedBack updates and copies a host that low-level discovery created. The server
// rejects read-only fields in the update, and would make the copy a discovered host too.
func TestDiscoveredHostPassedBack(t *testing.T) {
	client, api := newClearClient(t)
	ctx := t.Context()
	lld := createTestLLD(t, ctx, client)

	const all = zabbix.SelectExtendedOutput
	hosts, err := client.HostGet(ctx, zabbix.HostGetParameters{
		GetParams: zabbix.GetParams{Output: []string{"hostid", "status", "description", "flags"}}, HostIDs: []string{lld.DiscoveredHostID},
		SelectHostDiscovery: all, SelectHostGroups: all, SelectItems: all, SelectParentTemplates: all, SelectTags: all})
	if err != nil || len(hosts) != 1 {
		t.Fatalf("HostGet() = %+v, error %v; want 1 host", hosts, err)
	}
	host := hosts[0]
	if host.Flags != 4 || host.HostDiscovery == nil {
		t.Fatalf("host has flags %d and discovery data %+v, want a discovered host", host.Flags, host.HostDiscovery)
	}
	host.Description = new("changed")
	if _, err := client.HostUpdate(ctx, []zabbix.Host{host}); err != nil {
		t.Errorf("HostUpdate() with the discovered host: %v", err)
	}

	host.Host, host.Groups = "test-discovered-copy-"+lld.DiscoveredHostID, []zabbix.HostGroup{{GroupID: "2"}}
	created, err := client.HostCreate(ctx, []zabbix.Host{host})
	if err != nil {
		t.Fatalf("HostCreate() with the discovered host: %v", err)
	}
	t.Cleanup(func() { api.call(t, "host.delete", created.HostIDs, nil) })
	var copied []struct{ Flags, Description string }
	api.call(t, "host.get", map[string]any{"hostids": created.HostIDs, "output": []string{"flags", "description"}}, &copied)
	if copied[0].Flags != "0" || copied[0].Description != "changed" {
		t.Errorf("the copy has flags %s and description %q, want 0 (a plain host) and %q", copied[0].Flags, copied[0].Description, "changed")
	}
}
