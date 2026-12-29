//go:build integration

package zabbix_test

import (
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// TestUpdateInheritedAndDiscoveredItems updates items whose definition belongs to a template or an item
// prototype: only the ID with the changed fields works. Passing the whole item with a new name must
// return the server's error, not drop the change.
func TestUpdateInheritedAndDiscoveredItems(t *testing.T) {
	ctx := t.Context()
	client, api := newClearClient(t)

	suffix := time.Now().Format("20060102150405.000000")
	templateID := api.createTemplate(t, map[string]any{"host": "test-inherited-item-" + suffix, "groups": []any{map[string]any{"groupid": "1"}}})
	api.call(t, "item.create", map[string]any{"hostid": templateID, "name": "inherited", "key_": "inherited", "type": 2, "value_type": 4}, nil)
	hostID := clearTestHost(t, api, map[string]any{"templates": []any{map[string]any{"templateid": templateID}}})
	inherited, err := client.ItemGet(ctx, zabbix.ItemGetParams{HostIDs: []string{hostID}, GetParams: zabbix.GetParams{Output: []string{"itemid"}}})
	if err != nil || len(inherited) != 1 {
		t.Fatalf("ItemGet() of the inherited item = %d items, error %v; want 1", len(inherited), err)
	}

	for _, tt := range []struct {
		name, itemID string
	}{
		{"inherited", inherited[0].ItemID},
		{"discovered", createTestLLD(t, ctx, client).DiscoveredItemID},
	} {
		t.Run(tt.name, func(t *testing.T) {
			item := getItem(t, ctx, client, tt.itemID)
			if isInherited := item.TemplateID != "0"; isInherited != (tt.name == "inherited") {
				t.Fatalf("TemplateID = %q for a %s item", item.TemplateID, tt.name)
			}
			item.Name = "changed"
			if _, err := client.ItemUpdate(ctx, []zabbix.Item{item}); err == nil {
				t.Errorf("ItemUpdate() with the whole item and a new name: no error; the name is now %q",
					getItem(t, ctx, client, tt.itemID).Name)
			}

			if _, err := client.ItemUpdate(ctx, []zabbix.Item{{ItemID: tt.itemID, Status: new(zabbix.ItemStatusDisabled)}}); err != nil {
				t.Fatalf("ItemUpdate() with the ID and the status: %v", err)
			}
			if got := getItem(t, ctx, client, tt.itemID).Status; got == nil || *got != zabbix.ItemStatusDisabled {
				t.Errorf("status = %v after ItemUpdate(), want %d", deref(got), zabbix.ItemStatusDisabled)
			}
		})
	}
}
