//go:build integration

package zabbix_test

import (
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

var testMaintenances atomic.Int64 // makes the names unique: two can be created within a microsecond

// newTestMaintenance returns a valid maintenance of the host "Zabbix server" with a unique name.
func newTestMaintenance(name string, periods ...zabbix.MaintenanceTimePeriod) zabbix.Maintenance {
	now := time.Now().Unix()
	if len(periods) == 0 {
		periods = []zabbix.MaintenanceTimePeriod{{StartDate: now, Period: zabbix.MaintenanceDefaultPeriodSeconds}}
	}
	return zabbix.Maintenance{
		Name:        "test-" + name + "-" + time.Now().Format("20060102150405.000000") + "-" + strconv.FormatInt(testMaintenances.Add(1), 10),
		ActiveSince: now, ActiveTill: now + 7200,
		Hosts:       []zabbix.HostRef{{HostID: "10084"}},
		TimePeriods: periods,
	}
}

// createMaintenances creates the maintenances and deletes them after the test.
func createMaintenances(t *testing.T, client zabbix.Client, api *rawAPI, maintenances ...zabbix.Maintenance) []string {
	t.Helper()
	resp, err := client.MaintenanceCreate(t.Context(), maintenances)
	if err != nil {
		t.Fatalf("MaintenanceCreate() error: %v", err)
	}
	t.Cleanup(func() { api.call(t, "maintenance.delete", resp.MaintenanceIDs, nil) })
	if len(resp.MaintenanceIDs) != len(maintenances) {
		t.Fatalf("MaintenanceCreate() returned IDs %v, want %d", resp.MaintenanceIDs, len(maintenances))
	}
	return resp.MaintenanceIDs
}

func TestMaintenanceBatch(t *testing.T) {
	client, api := newClearClient(t)

	// The first name sorts last, so the order can't come from sorting.
	ids := createMaintenances(t, client, api, newTestMaintenance("z-first"), newTestMaintenance("a-second"))
	names := func(t *testing.T) []string {
		t.Helper()
		var names []string
		for _, id := range ids {
			names = append(names, findMaintenance(t, getMaintenances(t, client, zabbix.MaintenanceGetParams{MaintenanceIDs: ids}), id).Name)
		}
		return names
	}
	if got := names(t); got[0][:12] != "test-z-first" || got[1][:13] != "test-a-second" {
		t.Errorf("MaintenanceCreate() returned the IDs of %v, want z-first and a-second", got)
	}

	t.Run("create with an invalid one", func(t *testing.T) {
		valid, invalid := newTestMaintenance("batch-valid"), newTestMaintenance("batch-invalid")
		invalid.TimePeriods = nil
		if resp, err := client.MaintenanceCreate(t.Context(), []zabbix.Maintenance{valid, invalid}); err == nil {
			api.call(t, "maintenance.delete", resp.MaintenanceIDs, nil)
			t.Fatal("MaintenanceCreate() with an invalid maintenance returned no error")
		}
		n, err := client.MaintenanceCount(t.Context(), zabbix.MaintenanceGetParams{GetParams: zabbix.GetParams{Filter: map[string]any{"name": valid.Name}}})
		if err != nil || n != 0 {
			t.Errorf("the valid maintenance was created: count %d, error %v", n, err)
		}
	})

	t.Run("update", func(t *testing.T) {
		newNames := []string{newTestMaintenance("z-renamed").Name, newTestMaintenance("a-renamed").Name}
		resp, err := client.MaintenanceUpdate(t.Context(), []zabbix.Maintenance{
			{MaintenanceID: ids[0], Name: newNames[0]}, {MaintenanceID: ids[1], Name: newNames[1]}})
		if err != nil {
			t.Fatalf("MaintenanceUpdate() error: %v", err)
		}
		if !slices.Equal(resp.MaintenanceIDs, ids) {
			t.Errorf("MaintenanceUpdate() returned %v, want %v", resp.MaintenanceIDs, ids)
		}
		if got := names(t); !slices.Equal(got, newNames) {
			t.Errorf("names after the update = %v, want %v", got, newNames)
		}
	})

	t.Run("update with an invalid one", func(t *testing.T) {
		before := names(t)
		if _, err := client.MaintenanceUpdate(t.Context(), []zabbix.Maintenance{
			{MaintenanceID: ids[0], Name: "test-must-not-be-stored"}, {MaintenanceID: ids[1], TimePeriods: []zabbix.MaintenanceTimePeriod{}},
		}); err == nil {
			t.Fatal("MaintenanceUpdate() with an invalid maintenance returned no error")
		}
		if got := names(t); !slices.Equal(got, before) {
			t.Errorf("names after the failed update = %v, want unchanged %v", got, before)
		}
	})
}
