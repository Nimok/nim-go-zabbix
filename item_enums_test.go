//go:build integration

package zabbix_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

type itemInventoryLink struct {
	link  zabbix.ItemInventoryLink
	field string // name in the host inventory
}

var itemInventoryLinks = []itemInventoryLink{
	{zabbix.ItemInventoryLinkType, "type"},
	{zabbix.ItemInventoryLinkTypeFull, "type_full"},
	{zabbix.ItemInventoryLinkName, "name"},
	{zabbix.ItemInventoryLinkAlias, "alias"},
	{zabbix.ItemInventoryLinkOS, "os"},
	{zabbix.ItemInventoryLinkOSFull, "os_full"},
	{zabbix.ItemInventoryLinkOSShort, "os_short"},
	{zabbix.ItemInventoryLinkSerialNoA, "serialno_a"},
	{zabbix.ItemInventoryLinkSerialNoB, "serialno_b"},
	{zabbix.ItemInventoryLinkTag, "tag"},
	{zabbix.ItemInventoryLinkAssetTag, "asset_tag"},
	{zabbix.ItemInventoryLinkMACAddressA, "macaddress_a"},
	{zabbix.ItemInventoryLinkMACAddressB, "macaddress_b"},
	{zabbix.ItemInventoryLinkHardware, "hardware"},
	{zabbix.ItemInventoryLinkHardwareFull, "hardware_full"},
	{zabbix.ItemInventoryLinkSoftware, "software"},
	{zabbix.ItemInventoryLinkSoftwareFull, "software_full"},
	{zabbix.ItemInventoryLinkSoftwareAppA, "software_app_a"},
	{zabbix.ItemInventoryLinkSoftwareAppB, "software_app_b"},
	{zabbix.ItemInventoryLinkSoftwareAppC, "software_app_c"},
	{zabbix.ItemInventoryLinkSoftwareAppD, "software_app_d"},
	{zabbix.ItemInventoryLinkSoftwareAppE, "software_app_e"},
	{zabbix.ItemInventoryLinkContact, "contact"},
	{zabbix.ItemInventoryLinkLocation, "location"},
	{zabbix.ItemInventoryLinkLocationLat, "location_lat"},
	{zabbix.ItemInventoryLinkLocationLon, "location_lon"},
	{zabbix.ItemInventoryLinkNotes, "notes"},
	{zabbix.ItemInventoryLinkChassis, "chassis"},
	{zabbix.ItemInventoryLinkModel, "model"},
	{zabbix.ItemInventoryLinkHWArch, "hw_arch"},
	{zabbix.ItemInventoryLinkVendor, "vendor"},
	{zabbix.ItemInventoryLinkContractNumber, "contract_number"},
	{zabbix.ItemInventoryLinkInstallerName, "installer_name"},
	{zabbix.ItemInventoryLinkDeploymentStatus, "deployment_status"},
	{zabbix.ItemInventoryLinkURLA, "url_a"},
	{zabbix.ItemInventoryLinkURLB, "url_b"},
	{zabbix.ItemInventoryLinkURLC, "url_c"},
	{zabbix.ItemInventoryLinkHostNetworks, "host_networks"},
	{zabbix.ItemInventoryLinkHostNetmask, "host_netmask"},
	{zabbix.ItemInventoryLinkHostRouter, "host_router"},
	{zabbix.ItemInventoryLinkOOBIP, "oob_ip"},
	{zabbix.ItemInventoryLinkOOBNetmask, "oob_netmask"},
	{zabbix.ItemInventoryLinkOOBRouter, "oob_router"},
	{zabbix.ItemInventoryLinkDateHWPurchase, "date_hw_purchase"},
	{zabbix.ItemInventoryLinkDateHWInstall, "date_hw_install"},
	{zabbix.ItemInventoryLinkDateHWExpiry, "date_hw_expiry"},
	{zabbix.ItemInventoryLinkDateHWDecomm, "date_hw_decomm"},
	{zabbix.ItemInventoryLinkSiteAddressA, "site_address_a"},
	{zabbix.ItemInventoryLinkSiteAddressB, "site_address_b"},
	{zabbix.ItemInventoryLinkSiteAddressC, "site_address_c"},
	{zabbix.ItemInventoryLinkSiteCity, "site_city"},
	{zabbix.ItemInventoryLinkSiteState, "site_state"},
	{zabbix.ItemInventoryLinkSiteCountry, "site_country"},
	{zabbix.ItemInventoryLinkSiteZIP, "site_zip"},
	{zabbix.ItemInventoryLinkSiteRack, "site_rack"},
	{zabbix.ItemInventoryLinkSiteNotes, "site_notes"},
	{zabbix.ItemInventoryLinkPOC1Name, "poc_1_name"},
	{zabbix.ItemInventoryLinkPOC1Email, "poc_1_email"},
	{zabbix.ItemInventoryLinkPOC1PhoneA, "poc_1_phone_a"},
	{zabbix.ItemInventoryLinkPOC1PhoneB, "poc_1_phone_b"},
	{zabbix.ItemInventoryLinkPOC1Cell, "poc_1_cell"},
	{zabbix.ItemInventoryLinkPOC1Screen, "poc_1_screen"},
	{zabbix.ItemInventoryLinkPOC1Notes, "poc_1_notes"},
	{zabbix.ItemInventoryLinkPOC2Name, "poc_2_name"},
	{zabbix.ItemInventoryLinkPOC2Email, "poc_2_email"},
	{zabbix.ItemInventoryLinkPOC2PhoneA, "poc_2_phone_a"},
	{zabbix.ItemInventoryLinkPOC2PhoneB, "poc_2_phone_b"},
	{zabbix.ItemInventoryLinkPOC2Cell, "poc_2_cell"},
	{zabbix.ItemInventoryLinkPOC2Screen, "poc_2_screen"},
	{zabbix.ItemInventoryLinkPOC2Notes, "poc_2_notes"},
}

// TestItemInventoryLinks links an item to every inventory field, sends each one the name of its field as
// the value, and checks which inventory field the server stored it in.
func TestItemInventoryLinks(t *testing.T) {
	ctx := t.Context()
	client, api := newClearClient(t)
	hostID := clearTestHost(t, api, map[string]any{"inventory_mode": zabbix.InventoryAuto})

	var items []zabbix.Item
	for _, l := range itemInventoryLinks {
		items = append(items, zabbix.Item{HostID: hostID, Name: l.field, Key: l.field, InventoryLink: new(l.link),
			Type: new(zabbix.ItemTypeTrapper), ValueType: new(zabbix.ItemValueTypeText)})
	}
	created, err := client.ItemCreate(ctx, items)
	if err != nil {
		t.Fatalf("ItemCreate() error: %v", err)
	}
	var push zabbix.HistoryPushParams
	for i, l := range itemInventoryLinks {
		push = append(push, zabbix.HistoryPushValue{ItemID: created.ItemIDs[i], Value: l.field})
	}
	pushTestHistory(t, ctx, client, push)

	var inventory map[string]string
	wrong := func() []string {
		var hosts []struct{ Inventory map[string]string }
		api.call(t, "host.get", map[string]any{"hostids": hostID, "output": []string{"hostid"}, "selectInventory": "extend"}, &hosts)
		inventory = hosts[0].Inventory
		var fields []string
		for _, l := range itemInventoryLinks {
			if inventory[l.field] != l.field {
				fields = append(fields, fmt.Sprintf("%s = %q", l.field, inventory[l.field]))
			}
		}
		return fields
	}
	for deadline := time.Now().Add(30 * time.Second); len(wrong()) > 0; time.Sleep(500 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("inventory fields without their own name as the value: %s", strings.Join(wrong(), ", "))
		}
	}
	for field := range inventory {
		if field != "hostid" && field != "inventory_mode" && !slices.ContainsFunc(itemInventoryLinks, func(l itemInventoryLink) bool { return l.field == field }) {
			t.Errorf("inventory field %s has no constant", field)
		}
	}
}

// TestItemEnumValues checks the constants against the values the server accepts, which it lists in the
// error for a wrong one.
func TestItemEnumValues(t *testing.T) {
	api := newRawAPI(t)
	hostID := clearTestHost(t, api, map[string]any{})
	links := []int{int(zabbix.ItemInventoryLinkNone)}
	for _, l := range itemInventoryLinks {
		links = append(links, int(l.link))
	}
	onOff := itemEnumValues(zabbix.ItemOptionOff, zabbix.ItemOptionOn)

	for _, tt := range []struct {
		field    string
		itemType zabbix.ItemType
		want     []int
	}{
		{"inventory_link", zabbix.ItemTypeTrapper, links},
		{"request_method", zabbix.ItemTypeHTTPAgent, itemEnumValues(zabbix.ItemRequestMethodGET, zabbix.ItemRequestMethodPOST,
			zabbix.ItemRequestMethodPUT, zabbix.ItemRequestMethodHEAD)},
		{"post_type", zabbix.ItemTypeHTTPAgent, itemEnumValues(zabbix.ItemPostTypeRaw, zabbix.ItemPostTypeJSON, zabbix.ItemPostTypeXML)},
		{"retrieve_mode", zabbix.ItemTypeHTTPAgent, itemEnumValues(zabbix.ItemRetrieveModeBody, zabbix.ItemRetrieveModeHeaders, zabbix.ItemRetrieveModeBoth)},
		{"output_format", zabbix.ItemTypeHTTPAgent, itemEnumValues(zabbix.ItemOutputFormatRaw, zabbix.ItemOutputFormatJSON)},
		{"authtype", zabbix.ItemTypeHTTPAgent, itemEnumValues(zabbix.ItemHTTPAuthNone, zabbix.ItemHTTPAuthBasic, zabbix.ItemHTTPAuthNTLM,
			zabbix.ItemHTTPAuthKerberos, zabbix.ItemHTTPAuthDigest)},
		{"authtype", zabbix.ItemTypeSSHAgent, itemEnumValues(zabbix.ItemSSHAuthPassword, zabbix.ItemSSHAuthPublicKey)},
		{"allow_traps", zabbix.ItemTypeHTTPAgent, onOff},
		{"follow_redirects", zabbix.ItemTypeHTTPAgent, onOff},
		{"verify_host", zabbix.ItemTypeHTTPAgent, onOff},
		{"verify_peer", zabbix.ItemTypeHTTPAgent, onOff},
	} {
		t.Run(fmt.Sprintf("%s of type %d", tt.field, tt.itemType), func(t *testing.T) {
			params := map[string]any{"hostid": hostID, "name": "x", "key_": "x", "type": tt.itemType, "value_type": zabbix.ItemValueTypeText, tt.field: 99}
			if tt.itemType != zabbix.ItemTypeTrapper {
				params["delay"] = "1h"
			}
			if tt.itemType == zabbix.ItemTypeHTTPAgent {
				params["url"] = "http://127.0.0.1"
			}
			checkItemEnumValues(t, api.try("item.create", params, nil), tt.want)
		})
	}
	t.Run("value map mapping type", func(t *testing.T) {
		checkItemEnumValues(t, api.try("valuemap.create", map[string]any{"hostid": hostID, "name": "x",
			"mappings": []any{map[string]any{"type": 99, "value": "1", "newvalue": "x"}}}, nil),
			itemEnumValues(zabbix.ItemValueMapMappingEquals, zabbix.ItemValueMapMappingGreaterOrEqual, zabbix.ItemValueMapMappingLessOrEqual,
				zabbix.ItemValueMapMappingInRange, zabbix.ItemValueMapMappingRegexp, zabbix.ItemValueMapMappingDefault))
	})
}

func itemEnumValues[T ~int](constants ...T) []int {
	var out []int
	for _, c := range constants {
		out = append(out, int(c))
	}
	return out
}

func checkItemEnumValues(t *testing.T, err error, want []int) {
	t.Helper()
	text := strings.Trim(strings.ReplaceAll(fmt.Sprint(want), " ", ", "), "[]")
	if err == nil || !strings.HasSuffix(err.Error(), "value must be one of "+text+".") {
		t.Errorf("the constants are %s, but the server returned: %v", text, err)
	}
}

// TestItemEnumsAreStored sets the typed fields and reads them back, including the types of a value map.
func TestItemEnumsAreStored(t *testing.T) {
	ctx := t.Context()
	client, api := newClearClient(t)
	hostID := clearTestHost(t, api, map[string]any{})
	mappings := []zabbix.ItemValueMapMapping{
		{Type: zabbix.ItemValueMapMappingEquals, Value: "1", NewValue: "equals"},
		{Type: zabbix.ItemValueMapMappingGreaterOrEqual, Value: "100", NewValue: "at least"},
		{Type: zabbix.ItemValueMapMappingLessOrEqual, Value: "0", NewValue: "at most"},
		{Type: zabbix.ItemValueMapMappingInRange, Value: "2-10,20", NewValue: "in range"},
		{Type: zabbix.ItemValueMapMappingRegexp, Value: "^3", NewValue: "regexp"},
		{Type: zabbix.ItemValueMapMappingDefault, NewValue: "default"},
	}
	var valueMap struct{ ValueMapIDs []string }
	api.call(t, "valuemap.create", map[string]any{"hostid": hostID, "name": "types", "mappings": mappings}, &valueMap)

	want := zabbix.Item{
		HostID: hostID, Name: "enums", Key: "enums", Type: new(zabbix.ItemTypeHTTPAgent), ValueType: new(zabbix.ItemValueTypeFloat),
		Delay: "1h", URL: "http://127.0.0.1", ValueMapID: valueMap.ValueMapIDs[0], Posts: new("<a/>"),
		InventoryLink: new(zabbix.ItemInventoryLinkPOC2Notes), AuthType: new(zabbix.ItemHTTPAuthDigest), PostType: new(zabbix.ItemPostTypeXML),
		RequestMethod: new(zabbix.ItemRequestMethodPUT), RetrieveMode: new(zabbix.ItemRetrieveModeBoth), OutputFormat: new(zabbix.ItemOutputFormatJSON),
		AllowTraps: new(zabbix.ItemOptionOn), FollowRedirects: new(zabbix.ItemOptionOff), VerifyHost: new(zabbix.ItemOptionOn), VerifyPeer: new(zabbix.ItemOptionOn),
	}
	created, err := client.ItemCreate(ctx, []zabbix.Item{want})
	if err != nil {
		t.Fatalf("ItemCreate() error: %v", err)
	}
	items, err := client.ItemGet(ctx, zabbix.ItemGetParams{ItemIDs: created.ItemIDs, SelectValueMap: zabbix.SelectExtendedOutput,
		GetParams: zabbix.GetParams{Output: []string{"itemid", "hostid", "name", "key_", "type", "value_type", "delay", "url", "valuemapid", "posts",
			"inventory_link", "authtype", "post_type", "request_method", "retrieve_mode", "output_format", "allow_traps", "follow_redirects", "verify_host", "verify_peer"}}})
	if err != nil || len(items) != 1 {
		t.Fatalf("ItemGet() = %d items, error %v; want 1", len(items), err)
	}
	if got := items[0].ValueMap; got == nil || !slices.Equal(got.Mappings, mappings) {
		t.Errorf("ValueMap = %+v, want the mappings %+v", got, mappings)
	}
	want.ItemID, want.ValueMap = created.ItemIDs[0], items[0].ValueMap
	checkUnchanged(t, want, items[0])
}

// TestLostItem stops discovering an item, which the LLD rule then disables.
func TestLostItem(t *testing.T) {
	ctx := t.Context()
	client := newAuthenticatedClient(t)
	defer client.Logout(ctx)
	lld := createTestLLD(t, ctx, client)

	get := func() zabbix.Item {
		t.Helper()
		items, err := client.ItemGet(ctx, zabbix.ItemGetParams{ItemIDs: []string{lld.DiscoveredItemID},
			GetParams: zabbix.GetParams{Output: []string{"itemid", "flags", "status"}}, SelectItemDiscovery: zabbix.SelectExtendedOutput})
		if err != nil || len(items) != 1 || items[0].ItemDiscovery == nil {
			t.Fatalf("ItemGet() = %+v, error %v; want 1 item with discovery data", items, err)
		}
		return items[0]
	}
	item := get()
	if item.Flags != zabbix.ObjectOriginDiscovered {
		t.Errorf("Flags = %d, want ObjectOriginDiscovered", item.Flags)
	}
	if d := item.ItemDiscovery; d.Status != zabbix.DiscoveryStatusDiscovered || d.DisableSource != zabbix.DisableSourceDefault {
		t.Errorf("a discovered item has discovery data %+v, want DiscoveryStatusDiscovered and DisableSourceDefault", d)
	}

	pushTestHistory(t, ctx, client, zabbix.HistoryPushParams{{ItemID: lld.RuleID, Value: "[]"}})
	for deadline := time.Now().Add(30 * time.Second); item.ItemDiscovery.Status != zabbix.DiscoveryStatusLost ||
		item.ItemDiscovery.DisableSource != zabbix.DisableSourceLLD; item = get() {
		if time.Now().After(deadline) {
			t.Fatalf("discovery data = %+v 30s after the last discovery, want DiscoveryStatusLost and DisableSourceLLD", item.ItemDiscovery)
		}
		time.Sleep(500 * time.Millisecond)
	}
	if item.Status == nil || *item.Status != zabbix.ItemStatusDisabled {
		t.Errorf("Status = %v for a lost item, want %d", deref(item.Status), zabbix.ItemStatusDisabled)
	}
}
