package zabbix_test

import (
	"context"
	"testing"

	zabbix "github.com/nimok/nim-go-zabbix"
)

func TestHostInterfaceCreateAndDelete(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	// Authenticate
	if err := client.Authenticate(); err != nil {
		t.Log("Initial auth failed:", err)
		t.FailNow()
	}

	if v := client.ServerVersion(); v.AtLeast(8, 0) {
		t.Skipf("hostinterface write methods were removed in Zabbix 8.0 (server is %s); see TestHostInterfacesManagedThroughHost", v)
	}

	// Create a host
	host := zabbix.Host{
		Host:        "test-host",
		Description: "Test host",
		Interfaces:  []zabbix.HostInterface{},
		Groups: []zabbix.HostGroup{
			{
				GroupID: "2",
			},
		},
		Macros: []zabbix.Macro{
			{
				Macro:       "{$MACRO_NAME}",
				Value:       "macro value",
				Description: "Test macro",
			},
		},
	}

	hostResp, err := client.HostCreate(ctx, []zabbix.Host{host})
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	interfaceCreateResp, err := client.HostInterfaceCreate(ctx, zabbix.HostInterface{
		HostID: hostResp.HostIDs[0],
		Type:   zabbix.InterfaceTypeSNMP,
		Main:   zabbix.MainInterfaceYes,
		UseIP:  zabbix.UseIPOptionIP,
		IP:     "127.0.0.1",
		Port:   "7777",
		Details: zabbix.InterfaceDetails{
			Version:   zabbix.SNMPv2c,
			Bulk:      zabbix.Ptr(zabbix.BulkEnabled),
			Community: "{$SNMP_COMMUNITY}",
		},
	})
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	_, err = client.HostInterfaceDelete(ctx, []string{interfaceCreateResp.HostInterfaceIDs[0]})
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	interfaceGetResp, err := client.HostInterfaceGet(ctx, zabbix.HostInterfaceGetParams{
		HostIDs: []string{hostResp.HostIDs[0]},
	})
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	_, err = client.HostDelete(ctx, hostResp.HostIDs)
	if err != nil {
		t.Log(err)
		t.Fail()
	}

	if len(interfaceGetResp) != 0 {
		t.Logf("Interfaces should be empty")
		t.FailNow()
	}

}

// TestHostInterfacesManagedThroughHost covers the way to add, change and remove host
// interfaces that works on every supported version, including Zabbix 8.0 where the
// hostinterface write methods are gone: host.massadd and host.update.
func TestHostInterfacesManagedThroughHost(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(); err != nil {
		t.Fatal("Initial auth failed:", err)
	}

	hostResp, err := client.HostCreate(ctx, []zabbix.Host{{
		Host:   "test-host-interfaces-via-host",
		Groups: []zabbix.HostGroup{{GroupID: "2"}},
		Interfaces: []zabbix.HostInterface{{
			Type:  zabbix.InterfaceTypeAgent,
			Main:  zabbix.MainInterfaceYes,
			UseIP: zabbix.UseIPOptionIP,
			IP:    "127.0.0.1",
			Port:  "10050",
		}},
	}})
	if err != nil {
		t.Fatal("host create failed:", err)
	}
	hostID := hostResp.HostIDs[0]
	t.Cleanup(func() {
		if _, err := client.HostDelete(context.Background(), []string{hostID}); err != nil {
			t.Log("host cleanup failed:", err)
		}
	})

	getInterfaces := func() []zabbix.HostInterface {
		t.Helper()
		ifaces, err := client.HostInterfaceGet(ctx, zabbix.HostInterfaceGetParams{
			GetParameters: zabbix.GetParameters{Output: zabbix.SelectExtendedOutput},
			HostIDs:       []string{hostID},
		})
		if err != nil {
			t.Fatal("hostinterface get failed:", err)
		}
		return ifaces
	}

	// Add: host.massadd only adds, existing interfaces are kept.
	_, err = client.HostMassAdd(ctx, zabbix.HostMassAddParams{
		Hosts: []zabbix.Host{{HostID: hostID}},
		Interfaces: []zabbix.HostInterface{{
			Type:  zabbix.InterfaceTypeSNMP,
			Main:  zabbix.MainInterfaceYes,
			UseIP: zabbix.UseIPOptionIP,
			IP:    "127.0.0.2",
			Port:  "161",
			Details: zabbix.InterfaceDetails{
				Version:   zabbix.SNMPv2c,
				Bulk:      zabbix.Ptr(zabbix.BulkEnabled),
				Community: "{$SNMP_COMMUNITY}",
			},
		}},
	})
	if err != nil {
		t.Fatal("host massadd failed:", err)
	}

	ifaces := getInterfaces()
	if len(ifaces) != 2 {
		t.Fatalf("got %d interfaces after massadd, want 2: %+v", len(ifaces), ifaces)
	}
	agent, snmp := findInterface(ifaces, zabbix.InterfaceTypeAgent), findInterface(ifaces, zabbix.InterfaceTypeSNMP)
	if agent == nil || snmp == nil {
		t.Fatalf("want one agent and one SNMP interface, got %+v", ifaces)
	}

	// Update: host.update replaces the host's interfaces with the given list. Interfaces
	// passed with their interfaceid are updated in place and keep their ID.
	agent.Port = "10051"
	_, err = client.HostUpdate(ctx, zabbix.Host{HostID: hostID, Interfaces: []zabbix.HostInterface{*agent, *snmp}})
	if err != nil {
		t.Fatal("host update (change port) failed:", err)
	}

	ifaces = getInterfaces()
	updated := findInterface(ifaces, zabbix.InterfaceTypeAgent)
	if len(ifaces) != 2 || updated == nil {
		t.Fatalf("want agent and SNMP interface after update, got %+v", ifaces)
	}
	if updated.InterfaceID != agent.InterfaceID || updated.Port != "10051" {
		t.Fatalf("agent interface = {ID:%s Port:%s}, want {ID:%s Port:10051}", updated.InterfaceID, updated.Port, agent.InterfaceID)
	}

	// Remove: interfaces left out of host.update are deleted.
	_, err = client.HostUpdate(ctx, zabbix.Host{HostID: hostID, Interfaces: []zabbix.HostInterface{*updated}})
	if err != nil {
		t.Fatal("host update (remove SNMP) failed:", err)
	}

	ifaces = getInterfaces()
	if len(ifaces) != 1 || ifaces[0].InterfaceID != agent.InterfaceID {
		t.Fatalf("want only interface %s after removing SNMP, got %+v", agent.InterfaceID, ifaces)
	}
}

// Zabbix 8.0 accepts user macros in the SNMP details max_repetitions and retries (both
// strings in the API); retries is new in 8.0 and older servers silently drop it.
func TestHostInterfaceSNMPDetailsMacros(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(); err != nil {
		t.Fatal("Initial auth failed:", err)
	}
	if v := client.ServerVersion(); !v.AtLeast(8, 0) {
		t.Skipf("macros in SNMP max_repetitions and the retries setting need Zabbix 8.0 (server is %s)", v)
	}

	hostResp, err := client.HostCreate(ctx, []zabbix.Host{{
		Host:   "test-host-snmp-details-macros",
		Groups: []zabbix.HostGroup{{GroupID: "2"}},
		Interfaces: []zabbix.HostInterface{{
			Type:  zabbix.InterfaceTypeSNMP,
			Main:  zabbix.MainInterfaceYes,
			UseIP: zabbix.UseIPOptionIP,
			IP:    "127.0.0.1",
			Port:  "161",
			Details: zabbix.InterfaceDetails{
				Version:        zabbix.SNMPv2c,
				Bulk:           zabbix.Ptr(zabbix.BulkEnabled),
				Community:      "public",
				MaxRepetitions: "{$SNMP.MAX_REPETITIONS}",
				Retries:        "{$SNMP.RETRIES}",
			},
		}},
	}})
	if err != nil {
		t.Fatal("host create failed:", err)
	}
	hostID := hostResp.HostIDs[0]
	t.Cleanup(func() {
		if _, err := client.HostDelete(context.Background(), []string{hostID}); err != nil {
			t.Log("host cleanup failed:", err)
		}
	})

	ifaces, err := client.HostInterfaceGet(ctx, zabbix.HostInterfaceGetParams{
		GetParameters: zabbix.GetParameters{Output: zabbix.SelectExtendedOutput},
		HostIDs:       []string{hostID},
	})
	if err != nil {
		t.Fatal("hostinterface get failed:", err)
	}
	if len(ifaces) != 1 {
		t.Fatalf("got %d interfaces, want 1: %+v", len(ifaces), ifaces)
	}
	d := ifaces[0].Details
	if d.MaxRepetitions != "{$SNMP.MAX_REPETITIONS}" || d.Retries != "{$SNMP.RETRIES}" {
		t.Fatalf("details = {MaxRepetitions:%q Retries:%q}, want {{$SNMP.MAX_REPETITIONS} {$SNMP.RETRIES}}", d.MaxRepetitions, d.Retries)
	}
}

func findInterface(ifaces []zabbix.HostInterface, typ zabbix.InterfaceType) *zabbix.HostInterface {
	for i := range ifaces {
		if ifaces[i].Type == typ {
			return &ifaces[i]
		}
	}
	return nil
}
