package zabbix_test

import (
	"context"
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
	if err := client.Authenticate(); err != nil {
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
			MaintenanceType: zabbix.MaintenanceTypeWithData,
			Hosts:           []zabbix.HostRef{{HostID: "10084"}},
			HostGroups:      []zabbix.HostGroupRef{{GroupID: groupID}},
			Tags: []zabbix.MaintenanceProblemTag{
				{Tag: "service", Operator: zabbix.MaintenanceTagOperatorContains, Value: "db"},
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
	if len(*maintenances) != 1 {
		t.Fatalf("expected 1 maintenance, got %d", len(*maintenances))
	}
	m := (*maintenances)[0]

	// Zabbix ignores select parameters it doesn't know, so a wrong parameter name
	// shows up here as missing data rather than as an error.
	if len(m.Hosts) != 1 || m.Hosts[0].HostID != "10084" {
		t.Errorf("SelectHosts: hosts = %+v, want [{HostID:10084}]", m.Hosts)
	}
	if len(m.ReturnedHostGroups) != 1 || m.ReturnedHostGroups[0].GroupID != groupID {
		t.Errorf("SelectHostGroups: hostgroups = %+v, want group %s", m.ReturnedHostGroups, groupID)
	}
	wantTag := zabbix.MaintenanceProblemTag{Tag: "service", Operator: zabbix.MaintenanceTagOperatorContains, Value: "db"}
	if len(m.Tags) != 1 || m.Tags[0] != wantTag {
		t.Errorf("SelectTags: tags = %+v, want [%+v]", m.Tags, wantTag)
	}
}

func TestUpdateMaintenance(t *testing.T) {

	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	if err := client.Authenticate(); err != nil {
		t.Log("Initial auth failed:", err)
		t.FailNow()
	}

	now := time.Now().Unix()
	createResp, err := client.MaintenanceCreate(ctx, zabbix.MaintenanceCreateParams{
		zabbix.Maintenance{
			Name:            "Test Maintenance Update " + time.Now().Format("20060102150405"),
			ActiveSince:     now + 60,
			ActiveTill:      now + 3600,
			Description:     "before update",
			MaintenanceType: zabbix.MaintenanceTypeWithData,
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
			Description:   updatedDescription,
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

	if len(*maintenances) == 0 {
		t.Log("Maintenance not found after update")
		t.FailNow()
	}

	if (*maintenances)[0].Description != updatedDescription {
		t.Logf("Maintenance description mismatch: got=%q want=%q", (*maintenances)[0].Description, updatedDescription)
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

	if err := client.Authenticate(); err != nil {
		t.Log("Initial auth failed:", err)
		t.FailNow()
	}

	now := time.Now().Unix()
	createResp, err := client.MaintenanceCreate(ctx, zabbix.MaintenanceCreateParams{
		zabbix.Maintenance{
			Name:            "Test Maintenance Delete " + time.Now().Format("20060102150405"),
			ActiveSince:     now + 60,
			ActiveTill:      now + 3600,
			Description:     "to be deleted",
			MaintenanceType: zabbix.MaintenanceTypeWithData,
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

	if len(*maintenances) != 0 {
		t.Logf("Expected maintenance to be deleted, but found %d result(s)", len(*maintenances))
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
	if err := client.Authenticate(); err != nil {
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
			Description:     "some descr",
			MaintenanceType: zabbix.MaintenanceTypeWithData,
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
	if len(*maintenances) != 1 {
		t.Logf("expected 1 maintenance, got %d", len(*maintenances))
		t.FailNow()
	}

	// Zabbix ignores select parameters it doesn't know, so a wrong parameter name
	// would show up here as missing groups rather than as an error.
	got := (*maintenances)[0].ReturnedHostGroups
	if len(got) != 1 || got[0].GroupID != groupID || got[0].Name != "Zabbix servers" {
		t.Logf("returned host groups = %+v, want [{GroupID:%s Name:Zabbix servers}]", got, groupID)
		t.Fail()
	}

}
