//go:build integration

package zabbix_test

import (
	"slices"
	"testing"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// TestItemBatch creates and updates several items in one request. A batch with one invalid item must
// change nothing.
func TestItemBatch(t *testing.T) {
	ctx := t.Context()
	client, api := newClearClient(t)
	hostID := clearTestHost(t, api, map[string]any{})

	trapper := func(key string) zabbix.Item {
		return zabbix.Item{HostID: hostID, Name: key, Key: key,
			Type: new(zabbix.ItemTypeTrapper), ValueType: new(zabbix.ItemValueTypeText)}
	}
	getItems := func(t *testing.T) []zabbix.Item {
		t.Helper()
		items, err := client.ItemGet(ctx, zabbix.ItemGetParams{HostIDs: []string{hostID},
			GetParams: zabbix.GetParams{Output: []string{"itemid", "key_", "name"}, SortField: []string{"itemid"}}})
		if err != nil {
			t.Fatalf("ItemGet() error: %v", err)
		}
		return items
	}

	// The keys are not in alphabetical order, so sorted IDs would not match them.
	created, err := client.ItemCreate(ctx, []zabbix.Item{trapper("batch.b"), trapper("batch.a")})
	if err != nil {
		t.Fatalf("ItemCreate() error: %v", err)
	}
	if len(created.ItemIDs) != 2 {
		t.Fatalf("ItemCreate() returned IDs %v, want 2", created.ItemIDs)
	}
	keys := map[string]string{}
	for _, item := range getItems(t) {
		keys[item.ItemID] = item.Key
	}
	if keys[created.ItemIDs[0]] != "batch.b" || keys[created.ItemIDs[1]] != "batch.a" {
		t.Errorf("ItemCreate() returned IDs %v for batch.b and batch.a, but the items are %v", created.ItemIDs, keys)
	}

	noKey := trapper("")
	noKey.Name = "no key"
	if _, err := client.ItemCreate(ctx, []zabbix.Item{trapper("batch.valid"), noKey}); err == nil {
		t.Error("ItemCreate() with an item without a key: no error")
	}
	if items := getItems(t); len(items) != 2 {
		t.Errorf("the host has %d items after the failed ItemCreate(), want 2", len(items))
	}

	order := []string{created.ItemIDs[1], created.ItemIDs[0]}
	updated, err := client.ItemUpdate(ctx, []zabbix.Item{{ItemID: order[0], Name: "a2"}, {ItemID: order[1], Name: "b2"}})
	if err != nil {
		t.Fatalf("ItemUpdate() error: %v", err)
	}
	if !slices.Equal(updated.ItemIDs, order) {
		t.Errorf("ItemUpdate() returned IDs %v, want %v", updated.ItemIDs, order)
	}

	const unknownID = "999999999"
	if _, err := client.ItemUpdate(ctx, []zabbix.Item{{ItemID: order[0], Name: "a3"}, {ItemID: unknownID, Name: "x"}}); err == nil {
		t.Error("ItemUpdate() with an unknown item: no error")
	}
	names := map[string]string{}
	for _, item := range getItems(t) {
		names[item.ItemID] = item.Name
	}
	if names[order[0]] != "a2" || names[order[1]] != "b2" {
		t.Errorf("item names = %v, want a2 and b2 as set by the last successful ItemUpdate()", names)
	}
}
