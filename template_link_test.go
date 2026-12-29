//go:build integration

package zabbix_test

import (
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// TestLinkFetchedTemplate links a template fetched with every select to a host, in each host method.
func TestLinkFetchedTemplate(t *testing.T) {
	client := newAuthenticatedClient(t)
	api := newRawAPI(t)
	all := zabbix.SelectExtendedOutput
	templates, err := client.TemplateGet(t.Context(), zabbix.TemplateGetParams{
		GetParams:  zabbix.GetParams{Output: all, Filter: map[string]any{"host": "ICMP Ping"}},
		SelectTags: all, SelectMacros: all, SelectTemplateGroups: all, SelectParentTemplates: all, SelectTemplates: all,
		SelectHosts: all, SelectItems: all, SelectTriggers: all, SelectGraphs: all, SelectHTTPTests: all,
		SelectDashboards: all, SelectValueMaps: all, SelectDiscoveries: all,
	})
	if err != nil || len(templates) != 1 || len(templates[0].Items) == 0 || len(templates[0].Tags) == 0 {
		t.Fatalf("TemplateGet() = %d templates, error %v; want 1 with items and tags", len(templates), err)
	}
	create := func(name string, templates []zabbix.Template) string {
		resp, err := client.HostCreate(t.Context(), []zabbix.Host{{Host: "test-link-" + name + time.Now().Format("-150405.000000"),
			Groups: []zabbix.HostGroup{{GroupID: "2"}}, Templates: templates,
			Interfaces: []zabbix.HostInterface{{Type: zabbix.InterfaceTypeAgent, IP: "127.0.0.1", Port: "10050", UseIP: zabbix.UseIPOptionIP, Main: zabbix.MainInterfaceYes}}}})
		if err != nil {
			t.Fatalf("HostCreate(%s): %v", name, err)
		}
		t.Cleanup(func() { api.call(t, "host.delete", resp.HostIDs, nil) })
		return resp.HostIDs[0]
	}
	ids := []string{create("create", templates), create("update", nil), create("massadd", nil)}
	if _, err := client.HostUpdate(t.Context(), []zabbix.Host{{HostID: ids[1], Templates: templates}}); err != nil {
		t.Errorf("HostUpdate(): %v", err)
	}
	if _, err := client.HostMassAdd(t.Context(), zabbix.HostMassAddParams{Hosts: []zabbix.Host{{HostID: ids[2]}}, Templates: templates}); err != nil {
		t.Errorf("HostMassAdd(): %v", err)
	}
	hosts, err := client.HostGet(t.Context(), zabbix.HostGetParams{HostIDs: ids, SelectParentTemplates: all})
	if err != nil || len(hosts) != 3 {
		t.Fatalf("HostGet() = %d hosts, error %v", len(hosts), err)
	}
	for _, h := range hosts {
		if len(h.ParentTemplates) != 1 || h.ParentTemplates[0].TemplateID != templates[0].TemplateID {
			t.Errorf("host %s has templates %+v", h.HostID, h.ParentTemplates)
		}
	}
}
