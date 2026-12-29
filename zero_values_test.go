//go:build integration

package zabbix_test

import (
	"context"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// For these fields 0 is a valid value but not the Zabbix default, so the library must send an
// explicit 0 instead of leaving the field out (#59).

func TestHostZeroEnumValuesAreStored(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("Initial auth failed:", err)
	}

	resp, err := client.HostCreate(ctx, []zabbix.Host{{
		Host:          "zero-values-" + time.Now().Format("20060102150405.000000"),
		Groups:        []zabbix.HostGroup{{GroupID: "2"}},
		InventoryMode: new(zabbix.InventoryManual), // server default: disabled (-1)
		IPMIAuthType:  new(zabbix.IPMINoAuth),      // server default: -1
		Interfaces: []zabbix.HostInterface{{
			Type:  zabbix.InterfaceTypeSNMP,
			Main:  zabbix.MainInterfaceYes,
			UseIP: zabbix.UseIPOptionIP,
			IP:    "127.0.0.1",
			Port:  "161",
			Details: zabbix.InterfaceDetails{
				Version:   zabbix.SNMPv2c,
				Bulk:      new(zabbix.BulkDisabled), // server default: enabled (1)
				Community: "public",
			},
		}},
	}})
	if err != nil {
		t.Fatal("Host create failed:", err)
	}
	hostID := resp.HostIDs[0]
	t.Cleanup(func() {
		if _, err := client.HostDelete(ctx, []string{hostID}); err != nil {
			t.Log("Host cleanup failed:", err)
		}
	})

	get := func() zabbix.Host {
		t.Helper()
		hosts, err := client.HostGet(ctx, zabbix.HostGetParams{
			GetParams:        zabbix.GetParams{Output: "extend"},
			HostIDs:          []string{hostID},
			SelectInterfaces: "extend",
		})
		if err != nil {
			t.Fatal("Host get failed:", err)
		}
		if len(hosts) != 1 {
			t.Fatalf("expected 1 host, got %d", len(hosts))
		}
		return hosts[0]
	}

	h := get()
	if h.InventoryMode == nil || *h.InventoryMode != zabbix.InventoryManual {
		t.Errorf("create: inventory_mode = %v, want %d (manual)", deref(h.InventoryMode), zabbix.InventoryManual)
	}
	if h.IPMIAuthType == nil || *h.IPMIAuthType != zabbix.IPMINoAuth {
		t.Errorf("create: ipmi_authtype = %v, want %d (none)", deref(h.IPMIAuthType), zabbix.IPMINoAuth)
	}
	if len(h.Interfaces) != 1 {
		t.Fatalf("create: got %d interfaces, want 1", len(h.Interfaces))
	}
	if bulk := h.Interfaces[0].Details.Bulk; bulk == nil || *bulk != zabbix.BulkDisabled {
		t.Errorf("create: details.bulk = %v, want %d (disabled)", deref(bulk), zabbix.BulkDisabled)
	}

	// Update away from 0 and back: on update, a missing field means "unchanged".
	for _, mode := range []zabbix.InventoryMode{zabbix.InventoryAuto, zabbix.InventoryManual} {
		if _, err := client.HostUpdate(ctx, []zabbix.Host{{HostID: hostID, InventoryMode: new(mode)}}); err != nil {
			t.Fatalf("Host update to inventory_mode %d failed: %v", mode, err)
		}
		if got := get().InventoryMode; got == nil || *got != mode {
			t.Errorf("update: inventory_mode = %v, want %d", deref(got), mode)
		}
	}

	// Leaving the fields unset keeps the server defaults.
	if _, err := client.HostUpdate(ctx, []zabbix.Host{{HostID: hostID, Description: new("unchanged enums")}}); err != nil {
		t.Fatal("Host update failed:", err)
	}
	if got := get().InventoryMode; got == nil || *got != zabbix.InventoryManual {
		t.Errorf("update without inventory_mode: inventory_mode = %v, want unchanged %d", deref(got), zabbix.InventoryManual)
	}
}

func TestMaintenanceTagOperatorEqualsIsStored(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("Initial auth failed:", err)
	}

	now := time.Now().Unix()
	resp, err := client.MaintenanceCreate(ctx, zabbix.MaintenanceCreateParams{zabbix.Maintenance{
		Name:        "Test Maintenance Tag Equals " + time.Now().Format("20060102150405.000000"),
		ActiveSince: now + 60,
		ActiveTill:  now + 3600,
		Hosts:       []zabbix.HostRef{{HostID: "10084"}},
		Tags: []zabbix.MaintenanceProblemTag{
			{Tag: "service", Operator: new(zabbix.MaintenanceTagOperatorEquals), Value: "db"}, // server default: contains (2)
			{Tag: "scope", Value: "web"}, // no operator: server default
		},
		TimePeriods: []zabbix.MaintenanceTimePeriod{{
			TimePeriodType: zabbix.MaintenanceTimePeriodOneTime,
			StartDate:      now + 60,
			Period:         zabbix.MaintenanceDefaultPeriodSeconds,
		}},
	}})
	if err != nil {
		t.Fatal("Maintenance create failed:", err)
	}
	t.Cleanup(func() {
		if _, err := client.MaintenanceDelete(ctx, zabbix.MaintenanceDeleteParams{resp.MaintenanceIDs[0]}); err != nil {
			t.Log("Maintenance cleanup failed:", err)
		}
	})

	maintenances, err := client.MaintenanceGet(ctx, zabbix.MaintenanceGetParams{
		MaintenanceIDs: resp.MaintenanceIDs,
		SelectTags:     "extend",
	})
	if err != nil {
		t.Fatal("Maintenance get failed:", err)
	}
	if len(maintenances) != 1 {
		t.Fatalf("expected 1 maintenance, got %d", len(maintenances))
	}

	want := map[string]int{"service": zabbix.MaintenanceTagOperatorEquals, "scope": zabbix.MaintenanceTagOperatorContains}
	tags := maintenances[0].Tags
	if len(tags) != len(want) {
		t.Fatalf("tags = %+v, want %d tags", tags, len(want))
	}
	for _, tag := range tags {
		if tag.Operator == nil || *tag.Operator != want[tag.Tag] {
			t.Errorf("tag %q: operator = %v, want %d", tag.Tag, deref(tag.Operator), want[tag.Tag])
		}
	}
}

// deref formats a pointer for test messages.
func deref[T any](p *T) any {
	if p == nil {
		return "<nil>"
	}
	return *p
}
