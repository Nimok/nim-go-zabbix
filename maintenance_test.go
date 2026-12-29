//go:build integration

package zabbix_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

func TestGetMaintenance(t *testing.T) {

	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("Initial auth failed:", err)
	}

	groups, err := client.HostgroupGet(ctx, zabbix.HostGroupGetParameters{
		GetParameters: zabbix.GetParameters{
			Filter: map[string]any{"name": "Zabbix servers"},
		},
	})
	if err != nil {
		t.Fatal("Host group get failed:", err)
	}
	if len(groups) != 1 {
		t.Fatalf("expected 1 host group named %q, got %d", "Zabbix servers", len(groups))
	}
	groupID := groups[0].GroupID

	// A fresh Zabbix has no maintenances, so create one with a host, a group and a tag
	// for the select parameters to return.
	now := time.Now().Unix()
	resp, err := client.MaintenanceCreate(ctx, zabbix.MaintenanceCreateParams{
		zabbix.Maintenance{
			Name:            "Test Maintenance Get " + time.Now().Format("20060102150405"),
			ActiveSince:     now + 60,
			ActiveTill:      now + 3600,
			MaintenanceType: new(zabbix.MaintenanceTypeWithData),
			Hosts:           []zabbix.HostRef{{HostID: "10084"}},
			HostGroups:      []zabbix.HostGroupRef{{GroupID: groupID}},
			Tags: []zabbix.MaintenanceProblemTag{
				{Tag: "service", Operator: new(zabbix.MaintenanceTagOperatorContains), Value: "db"},
			},
			TimePeriods: []zabbix.MaintenanceTimePeriod{
				{
					TimePeriodType: zabbix.MaintenanceTimePeriodOneTime,
					StartDate:      now + 60,
					Period:         zabbix.MaintenanceDefaultPeriodSeconds,
				},
			},
		},
	})
	if err != nil {
		t.Fatal("Maintenance create failed:", err)
	}
	if len(resp.MaintenanceIDs) != 1 {
		t.Fatalf("expected 1 maintenance id from create, got %v", resp.MaintenanceIDs)
	}
	t.Cleanup(func() {
		if _, err := client.MaintenanceDelete(ctx, zabbix.MaintenanceDeleteParams{resp.MaintenanceIDs[0]}); err != nil {
			t.Log("Maintenance cleanup failed:", err)
		}
	})

	maintenances, err := client.MaintenanceGet(ctx, zabbix.MaintenanceGetParams{
		GetParameters: zabbix.GetParameters{
			Output: "extend",
		},
		MaintenanceIDs:   resp.MaintenanceIDs,
		SelectHosts:      "extend",
		SelectHostGroups: "extend",
		SelectTags:       "extend",
	})
	if err != nil {
		t.Fatal("Maintenance get failed:", err)
	}
	if len(maintenances) != 1 {
		t.Fatalf("expected 1 maintenance, got %d", len(maintenances))
	}
	m := maintenances[0]

	// Zabbix ignores select parameters it doesn't know, so a wrong parameter name
	// shows up here as missing data rather than as an error.
	if len(m.Hosts) != 1 || m.Hosts[0].HostID != "10084" {
		t.Errorf("SelectHosts: hosts = %+v, want [{HostID:10084}]", m.Hosts)
	}
	if len(m.ReturnedHostGroups) != 1 || m.ReturnedHostGroups[0].GroupID != groupID {
		t.Errorf("SelectHostGroups: hostgroups = %+v, want group %s", m.ReturnedHostGroups, groupID)
	}
	if len(m.Tags) != 1 || !hasTag(m.Tags, "service", zabbix.MaintenanceTagOperatorContains, "db") {
		t.Errorf("SelectTags: tags = %+v, want [{Tag:service Operator:%d Value:db}]", m.Tags, zabbix.MaintenanceTagOperatorContains)
	}
}

func TestUpdateMaintenance(t *testing.T) {

	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	if err := client.Authenticate(context.Background()); err != nil {
		t.Log("Initial auth failed:", err)
		t.FailNow()
	}

	now := time.Now().Unix()
	createResp, err := client.MaintenanceCreate(ctx, zabbix.MaintenanceCreateParams{
		zabbix.Maintenance{
			Name:            "Test Maintenance Update " + time.Now().Format("20060102150405"),
			ActiveSince:     now + 60,
			ActiveTill:      now + 3600,
			Description:     new("before update"),
			MaintenanceType: new(zabbix.MaintenanceTypeWithData),
			Hosts: []zabbix.HostRef{
				{
					HostID: "10084",
				},
			},
			TimePeriods: []zabbix.MaintenanceTimePeriod{
				{
					TimePeriodType: zabbix.MaintenanceTimePeriodOneTime,
					StartDate:      now + 60,
					Period:         zabbix.MaintenanceDefaultPeriodSeconds,
				},
			},
		},
	})
	if err != nil {
		t.Log("Maintenance create failed:", err)
		t.FailNow()
	}

	if len(createResp.MaintenanceIDs) == 0 {
		t.Log("No maintenance id returned by create")
		t.FailNow()
	}

	defer func() {
		_, cleanupErr := client.MaintenanceDelete(ctx, zabbix.MaintenanceDeleteParams{createResp.MaintenanceIDs[0]})
		if cleanupErr != nil {
			t.Log("Maintenance cleanup failed:", cleanupErr)
		}
	}()

	updatedDescription := "after update"
	_, err = client.MaintenanceUpdate(ctx, zabbix.MaintenanceUpdateParams{
		zabbix.Maintenance{
			MaintenanceID: createResp.MaintenanceIDs[0],
			Description:   new(updatedDescription),
		},
	})
	if err != nil {
		t.Log("Maintenance update failed:", err)
		t.FailNow()
	}

	maintenances, err := client.MaintenanceGet(ctx, zabbix.MaintenanceGetParams{
		MaintenanceIDs: []string{createResp.MaintenanceIDs[0]},
	})
	if err != nil {
		t.Log("Maintenance get failed:", err)
		t.FailNow()
	}

	if len(maintenances) == 0 {
		t.Log("Maintenance not found after update")
		t.FailNow()
	}

	if d := maintenances[0].Description; d == nil || *d != updatedDescription {
		t.Logf("Maintenance description mismatch: got=%v want=%q", deref(d), updatedDescription)
		t.FailNow()
	}
}

func TestDeleteMaintenance(t *testing.T) {

	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	if err := client.Authenticate(context.Background()); err != nil {
		t.Log("Initial auth failed:", err)
		t.FailNow()
	}

	now := time.Now().Unix()
	createResp, err := client.MaintenanceCreate(ctx, zabbix.MaintenanceCreateParams{
		zabbix.Maintenance{
			Name:            "Test Maintenance Delete " + time.Now().Format("20060102150405"),
			ActiveSince:     now + 60,
			ActiveTill:      now + 3600,
			Description:     new("to be deleted"),
			MaintenanceType: new(zabbix.MaintenanceTypeWithData),
			Hosts: []zabbix.HostRef{
				{
					HostID: "10084",
				},
			},
			TimePeriods: []zabbix.MaintenanceTimePeriod{
				{
					TimePeriodType: zabbix.MaintenanceTimePeriodOneTime,
					StartDate:      now + 60,
					Period:         zabbix.MaintenanceDefaultPeriodSeconds,
				},
			},
		},
	})
	if err != nil {
		t.Log("Maintenance create failed:", err)
		t.FailNow()
	}

	if len(createResp.MaintenanceIDs) == 0 {
		t.Log("No maintenance id returned by create")
		t.FailNow()
	}

	deleteResp, err := client.MaintenanceDelete(ctx, zabbix.MaintenanceDeleteParams{createResp.MaintenanceIDs[0]})
	if err != nil {
		t.Log("Maintenance delete failed:", err)
		t.FailNow()
	}

	if len(deleteResp.MaintenanceIDs) == 0 {
		t.Log("No maintenance id returned by delete")
		t.FailNow()
	}

	if deleteResp.MaintenanceIDs[0] != createResp.MaintenanceIDs[0] {
		t.Logf("Maintenance ID mismatch between create and delete: create=%q delete=%q", createResp.MaintenanceIDs[0], deleteResp.MaintenanceIDs[0])
		t.FailNow()
	}

	maintenances, err := client.MaintenanceGet(ctx, zabbix.MaintenanceGetParams{
		MaintenanceIDs: []string{createResp.MaintenanceIDs[0]},
	})
	if err != nil {
		t.Log("Maintenance get failed:", err)
		t.FailNow()
	}

	if len(maintenances) != 0 {
		t.Logf("Expected maintenance to be deleted, but found %d result(s)", len(maintenances))
		t.FailNow()
	}
}

func TestCreateMaintenance(t *testing.T) {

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
	groups, err := client.HostgroupGet(ctx, zabbix.HostGroupGetParameters{
		GetParameters: zabbix.GetParameters{
			Filter: map[string]any{"name": "Zabbix servers"},
		},
	})
	if err != nil {
		t.Log("Host group get failed:", err)
		t.FailNow()
	}
	if len(groups) != 1 {
		t.Logf("expected 1 host group named %q, got %d", "Zabbix servers", len(groups))
		t.FailNow()
	}
	groupID := groups[0].GroupID

	now := time.Now().Unix()
	resp, err := client.MaintenanceCreate(ctx, zabbix.MaintenanceCreateParams{
		zabbix.Maintenance{
			Name:            "Test Maintenance Create " + time.Now().Format("20060102150405"),
			ActiveSince:     now + 60,
			ActiveTill:      now + 3600,
			Description:     new("some descr"),
			MaintenanceType: new(zabbix.MaintenanceTypeWithData),
			Hosts: []zabbix.HostRef{
				{
					HostID: "10084",
				},
			},
			HostGroups: []zabbix.HostGroupRef{
				{
					GroupID: groupID,
				},
			},
			TimePeriods: []zabbix.MaintenanceTimePeriod{
				{
					TimePeriodType: zabbix.MaintenanceTimePeriodOneTime,
					StartDate:      now + 60,
					Period:         zabbix.MaintenanceDefaultPeriodSeconds,
				},
			},
		},
	})

	if err != nil {
		t.Log("Maintenance create failed:", err)
		t.FailNow()
	}
	if len(resp.MaintenanceIDs) == 0 {
		t.Log("No maintenance id returned by create")
		t.FailNow()
	}

	defer func() {
		_, cleanupErr := client.MaintenanceDelete(ctx, zabbix.MaintenanceDeleteParams{resp.MaintenanceIDs[0]})
		if cleanupErr != nil {
			t.Log("Maintenance cleanup failed:", cleanupErr)
		}
	}()

	maintenances, err := client.MaintenanceGet(ctx, zabbix.MaintenanceGetParams{
		MaintenanceIDs:   resp.MaintenanceIDs,
		SelectHostGroups: []string{"groupid", "name"},
	})
	if err != nil {
		t.Log("Maintenance get failed:", err)
		t.FailNow()
	}
	if len(maintenances) != 1 {
		t.Logf("expected 1 maintenance, got %d", len(maintenances))
		t.FailNow()
	}

	// Zabbix ignores select parameters it doesn't know, so a wrong parameter name
	// would show up here as missing groups rather than as an error.
	got := maintenances[0].ReturnedHostGroups
	if len(got) != 1 || got[0].GroupID != groupID || got[0].Name != "Zabbix servers" {
		t.Logf("returned host groups = %+v, want [{GroupID:%s Name:Zabbix servers}]", got, groupID)
		t.Fail()
	}

}

// TestMaintenanceTriggersAndEventNames covers the maintenance targets added in Zabbix 8.0:
// triggers and event names on create/update, triggerids, selectTriggers and selectEventNames
// on get, and the "does not equal" / "does not contain" problem tag operators.
func TestMaintenanceTriggersAndEventNames(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("auth failed:", err)
	}
	if v := client.ServerVersion(); !v.AtLeast(8, 0) {
		t.Skipf("maintenance triggers and event names need Zabbix 8.0+, server is %s", v)
	}

	triggerIDs := hostTriggerIDs(t, "Zabbix server", 3)
	targetID, otherID, unusedID := triggerIDs[0], triggerIDs[1], triggerIDs[2]

	now := time.Now().Unix()
	resp, err := client.MaintenanceCreate(ctx, zabbix.MaintenanceCreateParams{
		zabbix.Maintenance{
			Name:            "Test Maintenance Triggers " + time.Now().Format("20060102150405"),
			ActiveSince:     now + 60,
			ActiveTill:      now + 3600,
			MaintenanceType: new(zabbix.MaintenanceTypeWithData),
			Triggers:        []zabbix.TriggerRef{{TriggerID: targetID}},
			EventNames: []zabbix.MaintenanceEventName{
				{Value: "cache usage"}, // operator defaults to contains
				{Operator: zabbix.MaintenanceEventNameOperatorNotContains, Value: "vmware"},
			},
			Tags: []zabbix.MaintenanceProblemTag{
				{Tag: "scope", Operator: new(zabbix.MaintenanceTagOperatorNotEquals), Value: "security"},
				{Tag: "component", Operator: new(zabbix.MaintenanceTagOperatorNotContains), Value: "net"},
			},
			TimePeriods: []zabbix.MaintenanceTimePeriod{
				{
					TimePeriodType: zabbix.MaintenanceTimePeriodOneTime,
					StartDate:      now + 60,
					Period:         zabbix.MaintenanceDefaultPeriodSeconds,
				},
			},
		},
	})
	if err != nil {
		t.Fatal("maintenance create failed:", err)
	}
	if len(resp.MaintenanceIDs) != 1 {
		t.Fatalf("expected 1 maintenance id, got %v", resp.MaintenanceIDs)
	}
	maintenanceID := resp.MaintenanceIDs[0]
	t.Cleanup(func() {
		if _, err := client.MaintenanceDelete(ctx, zabbix.MaintenanceDeleteParams{maintenanceID}); err != nil {
			t.Log("maintenance cleanup failed:", err)
		}
	})

	// triggerids finds the maintenance through its trigger, and only through its trigger.
	got := getMaintenances(t, client, zabbix.MaintenanceGetParams{
		TriggerIDs:       []string{targetID},
		SelectTriggers:   []string{"triggerid"},
		SelectEventNames: "extend",
		SelectTags:       "extend",
	})
	m := findMaintenance(t, got, maintenanceID)
	if ids := maintenanceTriggerIDs(m); !slices.Equal(ids, []string{targetID}) {
		t.Fatalf("selectTriggers: want [%s], got %v", targetID, ids)
	}
	wantNames := []zabbix.MaintenanceEventName{
		{Operator: zabbix.MaintenanceEventNameOperatorContains, Value: "cache usage"},
		{Operator: zabbix.MaintenanceEventNameOperatorNotContains, Value: "vmware"},
	}
	if !sameEventNames(m.EventNames, wantNames) {
		t.Fatalf("selectEventNames: want %+v, got %+v", wantNames, m.EventNames)
	}
	if !hasTag(m.Tags, "scope", zabbix.MaintenanceTagOperatorNotEquals, "security") ||
		!hasTag(m.Tags, "component", zabbix.MaintenanceTagOperatorNotContains, "net") {
		t.Fatalf("selectTags: want the not-equals and not-contains tags, got %+v", m.Tags)
	}

	for _, m := range getMaintenances(t, client, zabbix.MaintenanceGetParams{TriggerIDs: []string{unusedID}}) {
		if m.MaintenanceID == maintenanceID {
			t.Fatalf("triggerids %s matched maintenance %s, which does not target it", unusedID, maintenanceID)
		}
	}

	// Update replaces the trigger list.
	if _, err := client.MaintenanceUpdate(ctx, zabbix.MaintenanceUpdateParams{
		zabbix.Maintenance{
			MaintenanceID: maintenanceID,
			Triggers:      []zabbix.TriggerRef{{TriggerID: otherID}},
		},
	}); err != nil {
		t.Fatal("maintenance update failed:", err)
	}
	got = getMaintenances(t, client, zabbix.MaintenanceGetParams{
		MaintenanceIDs: []string{maintenanceID},
		SelectTriggers: []string{"triggerid"},
	})
	m = findMaintenance(t, got, maintenanceID)
	if ids := maintenanceTriggerIDs(m); !slices.Equal(ids, []string{otherID}) {
		t.Fatalf("after update: want triggers [%s], got %v", otherID, ids)
	}
}

func getMaintenances(t *testing.T, client zabbix.Client, params zabbix.MaintenanceGetParams) []zabbix.Maintenance {
	t.Helper()
	got, err := client.MaintenanceGet(context.Background(), params)
	if err != nil {
		t.Fatal("maintenance get failed:", err)
	}
	return got
}

func findMaintenance(t *testing.T, ms []zabbix.Maintenance, id string) zabbix.Maintenance {
	t.Helper()
	for _, m := range ms {
		if m.MaintenanceID == id {
			return m
		}
	}
	t.Fatalf("maintenance %s not returned (got %d maintenances)", id, len(ms))
	return zabbix.Maintenance{}
}

func maintenanceTriggerIDs(m zabbix.Maintenance) []string {
	ids := make([]string, 0, len(m.Triggers))
	for _, tr := range m.Triggers {
		ids = append(ids, tr.TriggerID)
	}
	return ids
}

func sameEventNames(got, want []zabbix.MaintenanceEventName) bool {
	if len(got) != len(want) {
		return false
	}
	for _, w := range want {
		if !slices.Contains(got, w) {
			return false
		}
	}
	return true
}

func hasTag(tags []zabbix.MaintenanceProblemTag, tag string, operator int, value string) bool {
	return slices.ContainsFunc(tags, func(t zabbix.MaintenanceProblemTag) bool {
		return t.Tag == tag && t.Operator != nil && *t.Operator == operator && t.Value == value
	})
}

// hostTriggerIDs returns the IDs of n triggers on the named host. The library has no
// trigger API, so this calls trigger.get directly with the bootstrap API token.
func hostTriggerIDs(t *testing.T, host string, n int) []string {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"method":  "trigger.get",
		"params": map[string]any{
			"output":    []string{"triggerid"},
			"filter":    map[string]any{"host": host},
			"sortfield": "triggerid",
			"limit":     n,
		},
		"id": 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json-rpc")
	req.Header.Set("Authorization", "Bearer "+token)
	httpResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal("trigger.get failed:", err)
	}
	defer httpResp.Body.Close()

	var rpc struct {
		Result []struct {
			TriggerID string `json:"triggerid"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
			Data    string `json:"data"`
		} `json:"error"`
	}
	if err := json.NewDecoder(httpResp.Body).Decode(&rpc); err != nil {
		t.Fatal("trigger.get decode failed:", err)
	}
	if rpc.Error != nil {
		t.Fatalf("trigger.get: %s %s", rpc.Error.Message, rpc.Error.Data)
	}
	if len(rpc.Result) < n {
		t.Fatalf("need %d triggers on host %q, found %d", n, host, len(rpc.Result))
	}
	ids := make([]string, n)
	for i, r := range rpc.Result[:n] {
		ids[i] = r.TriggerID
	}
	return ids
}
