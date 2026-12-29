//go:build integration

package zabbix_test

import (
	"slices"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// TestHostEnums sets each value of the host's enum fields and reads it back.
func TestHostEnums(t *testing.T) {
	client, api := newClearClient(t)
	ctx := t.Context()
	hostID := clearTestHost(t, api, map[string]any{})
	var proxy struct{ ProxyIDs []string }
	api.call(t, "proxy.create", map[string]any{"name": "test-host-enums-" + hostID, "operating_mode": 0}, &proxy)
	t.Cleanup(func() { api.call(t, "proxy.delete", proxy.ProxyIDs, nil) })
	var group struct {
		ProxyGroupIDs []string `json:"proxy_groupids"`
	}
	api.call(t, "proxygroup.create", map[string]any{"name": "test-host-enums-" + hostID}, &group)
	t.Cleanup(func() { api.call(t, "proxygroup.delete", group.ProxyGroupIDs, nil) })
	t.Cleanup(func() { // the proxy and group can only be deleted once the host doesn't use them
		api.call(t, "host.update", map[string]any{"hostid": hostID, "monitored_by": 0}, nil)
	})

	var hosts []zabbix.Host
	for _, v := range []zabbix.HostStatus{zabbix.HostStatusUnmonitored, zabbix.HostStatusMonitored} {
		hosts = append(hosts, zabbix.Host{Status: new(v)})
	}
	for _, v := range []zabbix.InventoryMode{zabbix.InventoryAuto, zabbix.InventoryManual, zabbix.InventoryDisabled} {
		hosts = append(hosts, zabbix.Host{InventoryMode: new(v)})
	}
	for _, v := range []zabbix.IPMIAuthType{zabbix.IPMINoAuth, zabbix.IPMIMD2, zabbix.IPMIMD5, zabbix.IPMIStraight, zabbix.IPMIOEM, zabbix.IPMIRMCPPlus, zabbix.IPMIAuthDefault} {
		hosts = append(hosts, zabbix.Host{IPMIAuthType: new(v)})
	}
	for _, v := range []zabbix.IPMIPrivilege{zabbix.IPMIPrivilegeCallback, zabbix.IPMIPrivilegeUser, zabbix.IPMIPrivilegeOperator, zabbix.IPMIPrivilegeAdmin, zabbix.IPMIPrivilegeOEM} {
		hosts = append(hosts, zabbix.Host{IPMIPrivilege: v})
	}
	hosts = append(hosts,
		zabbix.Host{MonitoredBy: new(zabbix.MonitoredByProxy), ProxyID: proxy.ProxyIDs[0]},
		zabbix.Host{MonitoredBy: new(zabbix.MonitoredByProxyGroup), ProxyGroupID: group.ProxyGroupIDs[0]},
		zabbix.Host{MonitoredBy: new(zabbix.MonitoredByServer)},
		zabbix.Host{TLSConnect: zabbix.TLSCert, TLSAccept: zabbix.TLSNoEncryption | zabbix.TLSCert})
	for _, want := range hosts {
		want.HostID = hostID
		if _, err := client.HostUpdate(ctx, []zabbix.Host{want}); err != nil {
			t.Errorf("HostUpdate(%+v) error: %v", want, err)
			continue
		}
		got, err := client.HostGet(ctx, zabbix.HostGetParams{GetParams: zabbix.GetParams{Output: zabbix.SelectExtendedOutput}, HostIDs: []string{hostID}})
		if err != nil || len(got) != 1 {
			t.Fatalf("HostGet() = %+v, error %v; want 1 host", got, err)
		}
		g := got[0]
		if want.Status != nil && *g.Status != *want.Status || want.InventoryMode != nil && *g.InventoryMode != *want.InventoryMode ||
			want.IPMIAuthType != nil && *g.IPMIAuthType != *want.IPMIAuthType || want.IPMIPrivilege != 0 && g.IPMIPrivilege != want.IPMIPrivilege ||
			want.MonitoredBy != nil && *g.MonitoredBy != *want.MonitoredBy ||
			want.TLSConnect != 0 && (g.TLSConnect != want.TLSConnect || g.TLSAccept != want.TLSAccept) {
			t.Errorf("after HostUpdate(%+v), HostGet() returned %+v", want, g)
		}
		if g.Flags != zabbix.ObjectOriginPlain || g.MaintenanceStatus != zabbix.HostMaintenanceStatusNone || g.ActiveAvailable != zabbix.AvailabilityUnknown {
			t.Errorf("new host has flags %d, maintenance status %d and availability %d, want all 0", g.Flags, g.MaintenanceStatus, g.ActiveAvailable)
		}
	}

	templates, err := client.HostGet(ctx, zabbix.HostGetParams{TemplatedHosts: true,
		GetParams: zabbix.GetParams{Output: []string{"status"}, Filter: map[string]any{"status": zabbix.HostStatusTemplate}, Limit: 1}})
	if err != nil || len(templates) != 1 || *templates[0].Status != zabbix.HostStatusTemplate {
		t.Errorf("HostGet() with TemplatedHosts = %+v, error %v; want 1 template", templates, err)
	}
}

// TestDiscoveredHost checks a host and host group that low-level discovery created: what HostGet and
// HostGroupGet return, passing the host back, and that discovery no longer finds them.
func TestDiscoveredHost(t *testing.T) {
	client, api := newClearClient(t)
	ctx := t.Context()
	lld := createTestLLD(t, ctx, client)

	const all = zabbix.SelectExtendedOutput
	hostParams := zabbix.HostGetParams{
		GetParams: zabbix.GetParams{Output: []string{"hostid", "status", "description", "flags"}}, HostIDs: []string{lld.DiscoveredHostID},
		SelectHostDiscovery: all, SelectHostGroups: all, SelectItems: all, SelectParentTemplates: all, SelectTags: all}
	groupParams := zabbix.HostGroupGetParams{GetParams: zabbix.GetParams{Output: all}, GroupIDs: []string{lld.DiscoveredGroup}}
	if client.ServerVersion().AtLeast(7, 4) {
		groupParams.SelectDiscoveryData = all
	} else {
		groupParams.SelectGroupDiscoveries = all // always empty from 7.4 on
	}
	get := func() (zabbix.Host, zabbix.HostGroup, zabbix.HostGroupDiscovery) {
		t.Helper()
		hosts, err := client.HostGet(ctx, hostParams)
		if err != nil || len(hosts) != 1 || hosts[0].HostDiscovery == nil {
			t.Fatalf("HostGet() = %+v, error %v; want 1 discovered host", hosts, err)
		}
		groups, err := client.HostGroupGet(ctx, groupParams)
		if err != nil || len(groups) != 1 {
			t.Fatalf("HostGroupGet() = %+v, error %v; want 1 group", groups, err)
		}
		discovery := slices.Concat(groups[0].DiscoveryData, groups[0].GroupDiscoveries)
		if len(discovery) != 1 {
			t.Fatalf("group discovery data = %+v, want 1 entry", discovery)
		}
		return hosts[0], groups[0], discovery[0]
	}

	host, group, groupDiscovery := get()
	if host.Flags != zabbix.ObjectOriginDiscovered || group.Flags != zabbix.ObjectOriginDiscovered {
		t.Errorf("flags of the host and group = %d and %d, want %d (discovered)", host.Flags, group.Flags, zabbix.ObjectOriginDiscovered)
	}
	if d := host.HostDiscovery; d.Status != zabbix.DiscoveryStatusDiscovered || d.DisableSource != zabbix.DisableSourceDefault || groupDiscovery.Status != zabbix.DiscoveryStatusDiscovered {
		t.Errorf("host discovery data = %+v and group discovery data = %+v, want both discovered", *d, groupDiscovery)
	}

	// The server rejects read-only fields in the update, and would make the copy a discovered host too.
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

	// By default, discovery disables what it no longer finds right away.
	pushTestHistory(t, ctx, client, []zabbix.HistoryPushValue{{ItemID: lld.RuleID, Value: `[]`}})
	for deadline := time.Now().Add(60 * time.Second); ; time.Sleep(time.Second) {
		host, _, groupDiscovery = get()
		d := host.HostDiscovery
		if d.Status == zabbix.DiscoveryStatusLost && d.DisableSource == zabbix.DisableSourceLLD &&
			*host.Status == zabbix.HostStatusUnmonitored && groupDiscovery.Status == zabbix.DiscoveryStatusLost {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("60s after the last discovery: host status %d, discovery data %+v and %+v; want a disabled, lost host in a lost group", *host.Status, *d, groupDiscovery)
		}
	}
}
