//go:build integration

package zabbix_test

import (
	"context"
	"reflect"
	"testing"
	"time"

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
	if err := client.Authenticate(context.Background()); err != nil {
		t.Log("Initial auth failed:", err)
		t.FailNow()
	}

	if v := client.ServerVersion(); v.AtLeast(8, 0) {
		t.Skipf("hostinterface write methods were removed in Zabbix 8.0 (server is %s); see TestHostInterfacesManagedThroughHost", v)
	}

	// Create a host
	host := zabbix.Host{
		Host:        "test-host",
		Description: new("Test host"),
		Interfaces:  []zabbix.HostInterface{},
		Groups: []zabbix.HostGroup{
			{
				GroupID: "2",
			},
		},
		Macros: []zabbix.Macro{
			{
				Macro:       "{$MACRO_NAME}",
				Value:       new("macro value"),
				Description: new("Test macro"),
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
			Bulk:      new(zabbix.BulkEnabled),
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
	if err := client.Authenticate(context.Background()); err != nil {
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
			GetParams: zabbix.GetParams{Output: zabbix.SelectExtendedOutput},
			HostIDs:   []string{hostID},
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
				Bulk:      new(zabbix.BulkEnabled),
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
	_, err = client.HostUpdate(ctx, []zabbix.Host{{HostID: hostID, Interfaces: []zabbix.HostInterface{*agent, *snmp}}})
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
	_, err = client.HostUpdate(ctx, []zabbix.Host{{HostID: hostID, Interfaces: []zabbix.HostInterface{*updated}}})
	if err != nil {
		t.Fatal("host update (remove SNMP) failed:", err)
	}

	ifaces = getInterfaces()
	if len(ifaces) != 1 || ifaces[0].InterfaceID != agent.InterfaceID {
		t.Fatalf("want only interface %s after removing SNMP, got %+v", agent.InterfaceID, ifaces)
	}
}

// TestInterfaceStatusIsNotSent passes interfaces with the polling status that HostInterfaceGet returns
// once the server has polled them to every write method. The server rejects those fields.
func TestInterfaceStatusIsNotSent(t *testing.T) {
	client, api := newClearClient(t)
	ctx := t.Context()
	polled := func(typ zabbix.InterfaceType, port string) zabbix.HostInterface {
		return zabbix.HostInterface{Type: typ, Main: zabbix.MainInterfaceYes, UseIP: zabbix.UseIPOptionIP, IP: "127.0.0.1", Port: port,
			Available: zabbix.InterfaceStateUnavailable, DisableUntil: 1797609482, Error: "Connection refused", ErrorsFrom: 1797609377}
	}
	checkPort := func(t *testing.T, hostID string, typ zabbix.InterfaceType, want string) zabbix.HostInterface {
		t.Helper()
		ifaces, err := client.HostInterfaceGet(ctx, zabbix.HostInterfaceGetParams{
			GetParams: zabbix.GetParams{Output: zabbix.SelectExtendedOutput}, HostIDs: []string{hostID}})
		if err != nil {
			t.Fatalf("HostInterfaceGet() error: %v", err)
		}
		got := findInterface(ifaces, typ)
		if got == nil || got.Port != want {
			t.Fatalf("interfaces = %+v, want one of type %d with port %s", ifaces, typ, want)
		}
		return *got
	}

	created, err := client.HostCreate(ctx, []zabbix.Host{{
		Host:       "test-interface-status-" + time.Now().Format("20060102150405.000000"),
		Groups:     []zabbix.HostGroup{{GroupID: "2"}},
		Interfaces: []zabbix.HostInterface{polled(zabbix.InterfaceTypeAgent, "10050")},
	}})
	if err != nil {
		t.Fatalf("HostCreate() error: %v", err)
	}
	hostID := created.HostIDs[0]
	t.Cleanup(func() { api.call(t, "host.delete", created.HostIDs, nil) })
	agent := checkPort(t, hostID, zabbix.InterfaceTypeAgent, "10050")

	update := polled(zabbix.InterfaceTypeAgent, "10051")
	update.InterfaceID, update.HostID = agent.InterfaceID, hostID
	list := []zabbix.HostInterface{update}
	if _, err := client.HostUpdate(ctx, []zabbix.Host{{HostID: hostID, Interfaces: list}}); err != nil {
		t.Fatalf("HostUpdate() error: %v", err)
	}
	if got := checkPort(t, hostID, zabbix.InterfaceTypeAgent, "10051"); got.InterfaceID != agent.InterfaceID {
		t.Errorf("HostUpdate() replaced interface %s with %s, want it updated in place", agent.InterfaceID, got.InterfaceID)
	}
	if !reflect.DeepEqual(list[0], update) {
		t.Error("HostUpdate() changed the caller's interface")
	}

	if _, err := client.HostMassAdd(ctx, zabbix.HostMassAddParams{Hosts: []zabbix.Host{{HostID: hostID}},
		Interfaces: []zabbix.HostInterface{polled(zabbix.InterfaceTypeJMX, "12345")}}); err != nil {
		t.Fatalf("HostMassAdd() error: %v", err)
	}
	checkPort(t, hostID, zabbix.InterfaceTypeJMX, "12345")

	if client.ServerVersion().AtLeast(8, 0) {
		return // the hostinterface write methods were removed
	}
	update.Port = "10052"
	if _, err := client.HostInterfaceUpdate(ctx, update); err != nil {
		t.Fatalf("HostInterfaceUpdate() error: %v", err)
	}
	checkPort(t, hostID, zabbix.InterfaceTypeAgent, "10052")
	create := polled(zabbix.InterfaceTypeIPMI, "623")
	create.HostID = hostID
	if _, err := client.HostInterfaceCreate(ctx, create); err != nil {
		t.Fatalf("HostInterfaceCreate() error: %v", err)
	}
	checkPort(t, hostID, zabbix.InterfaceTypeIPMI, "623")
}

// Zabbix 8.0 accepts user macros in the SNMP details max_repetitions and retries (both
// strings in the API); retries is new in 8.0 and older servers silently drop it.
func TestHostInterfaceSNMPDetailsMacros(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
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
				Bulk:           new(zabbix.BulkEnabled),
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
		GetParams: zabbix.GetParams{Output: zabbix.SelectExtendedOutput},
		HostIDs:   []string{hostID},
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
