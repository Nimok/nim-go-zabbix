//go:build integration

package zabbix_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// TestCount checks every Count method against the length of its Get method's result for the
// same parameters. Exact counts use a host the test creates, because the server's own host
// keeps discovering items and raising problems while the tests run.
func TestCount(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(ctx); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	defer client.Logout(ctx)

	// Fixture: a host with one agent interface and three trapper items, one with history.
	suffix := time.Now().Format("20060102150405.000000")
	hostResp, err := client.HostCreate(ctx, []zabbix.Host{{
		Host:   "test-count-" + suffix,
		Groups: []zabbix.HostGroup{{GroupID: "2"}},
		Interfaces: []zabbix.HostInterface{{
			Type: zabbix.InterfaceTypeAgent, Main: zabbix.MainInterfaceYes, UseIP: zabbix.UseIPOptionIP,
			IP: "127.0.0.1", Port: "10050",
		}},
	}})
	if err != nil {
		t.Fatalf("HostCreate() error: %v", err)
	}
	hostID := hostResp.HostIDs[0]
	defer client.HostDelete(ctx, hostResp.HostIDs)

	var itemIDs []string
	for i := range 3 {
		resp, err := client.ItemCreate(ctx, zabbix.ItemCreateParams{zabbix.Item{
			HostID:    hostID,
			Name:      fmt.Sprintf("Test Count %d", i),
			Key:       fmt.Sprintf("test.count[%d]", i),
			Type:      new(zabbix.ItemTypeTrapper),
			ValueType: new(zabbix.ItemValueTypeFloat),
		}})
		if err != nil {
			t.Fatalf("ItemCreate() error: %v", err)
		}
		itemIDs = append(itemIDs, resp.ItemIDs...)
	}
	now := time.Now().Unix()
	pushTestHistory(t, ctx, client, zabbix.HistoryPushParams{
		{ItemID: itemIDs[0], Value: "1", Clock: now - 2},
		{ItemID: itemIDs[0], Value: "2", Clock: now - 1},
		{ItemID: itemIDs[0], Value: "3", Clock: now},
	})
	waitForHistory(t, ctx, client, itemIDs[0], zabbix.ItemValueTypeFloat, 3)

	onHost := zabbix.GetParameters{Output: "extend"}
	ids := zabbix.GetParameters{Output: []string{"name"}} // smallest output; the count ignores it

	tests := []struct {
		name  string
		count func() (int, error)
		get   func() (int, error)
		want  int // -1: any number, as long as Count and Get agree
	}{
		{"Host", func() (int, error) {
			return client.HostCount(ctx, zabbix.HostGetParameters{HostIDs: []string{hostID}})
		}, func() (int, error) {
			r, err := client.HostGet(ctx, zabbix.HostGetParameters{GetParameters: onHost, HostIDs: []string{hostID}})
			return len(r), err
		}, 1},
		{"HostInterface", func() (int, error) {
			return client.HostInterfaceCount(ctx, zabbix.HostInterfaceGetParams{HostIDs: []string{hostID}})
		}, func() (int, error) {
			r, err := client.HostInterfaceGet(ctx, zabbix.HostInterfaceGetParams{GetParameters: onHost, HostIDs: []string{hostID}})
			return len(r), err
		}, 1},
		{"Item", func() (int, error) {
			return client.ItemCount(ctx, zabbix.ItemGetParams{HostIDs: []string{hostID}})
		}, func() (int, error) {
			r, err := client.ItemGet(ctx, zabbix.ItemGetParams{GetParameters: onHost, HostIDs: []string{hostID}})
			return len(r), err
		}, 3},
		{"History", func() (int, error) {
			return client.HistoryCount(ctx, zabbix.HistoryGetParams{
				History: new(zabbix.ItemValueTypeFloat), ItemIDs: itemIDs,
				// HistoryCount must drop this, as HistoryGet does: float history rejects it.
				MaxValueSize: new(zabbix.HistoryValueSizeUnlimited),
			})
		}, func() (int, error) {
			r, err := client.HistoryGet(ctx, zabbix.HistoryGetParams{GetParameters: onHost,
				History: new(zabbix.ItemValueTypeFloat), ItemIDs: itemIDs})
			return len(r), err
		}, 3},
		{"Trend", func() (int, error) {
			return client.TrendCount(ctx, zabbix.TrendGetParams{ItemIDs: itemIDs})
		}, func() (int, error) {
			r, err := client.TrendGet(ctx, zabbix.TrendGetParams{ItemIDs: itemIDs})
			return len(r), err
		}, 0}, // trends are written hourly
		{"Problem", func() (int, error) {
			return client.ProblemCount(ctx, zabbix.ProblemGetParams{HostIDs: []string{hostID}})
		}, func() (int, error) {
			r, err := client.ProblemGet(ctx, zabbix.ProblemGetParams{GetParameters: onHost, HostIDs: []string{hostID}})
			return len(r), err
		}, 0},
		{"Maintenance", func() (int, error) {
			return client.MaintenanceCount(ctx, zabbix.MaintenanceGetParams{HostIDs: []string{hostID}})
		}, func() (int, error) {
			r, err := client.MaintenanceGet(ctx, zabbix.MaintenanceGetParams{GetParameters: onHost, HostIDs: []string{hostID}})
			return len(r), err
		}, 0},
		// Objects the tests don't create while this test runs: all of them.
		{"Hostgroup", func() (int, error) {
			return client.HostgroupCount(ctx, zabbix.HostGroupGetParameters{})
		}, func() (int, error) {
			r, err := client.HostgroupGet(ctx, zabbix.HostGroupGetParameters{GetParameters: ids})
			return len(r), err
		}, -1},
		{"Template", func() (int, error) {
			return client.TemplateCount(ctx, zabbix.TemplateGetParameters{})
		}, func() (int, error) {
			r, err := client.TemplateGet(ctx, zabbix.TemplateGetParameters{GetParameters: ids})
			return len(r), err
		}, -1},
		{"Proxy", func() (int, error) {
			return client.ProxyCount(ctx, zabbix.ProxyGetParameters{})
		}, func() (int, error) {
			r, err := client.ProxyGet(ctx, zabbix.ProxyGetParameters{GetParameters: ids})
			return len(r), err
		}, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.count()
			if err != nil {
				t.Fatalf("%sCount() error: %v", tt.name, err)
			}
			listed, err := tt.get()
			if err != nil {
				t.Fatalf("%sGet() error: %v", tt.name, err)
			}
			if got != listed {
				t.Fatalf("%sCount() = %d, but %sGet() returned %d", tt.name, got, tt.name, listed)
			}
			if tt.want >= 0 && got != tt.want {
				t.Fatalf("%sCount() = %d, want %d", tt.name, got, tt.want)
			}
		})
	}
}
