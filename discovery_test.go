//go:build integration

package zabbix_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// rawCall calls a Zabbix API method this library doesn't wrap (yet), authenticated with the
// bootstrap token. It fails the test on any error and decodes the result into result.
func rawCall(t *testing.T, method string, params any, result any) {
	t.Helper()

	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method, "params": params, "id": 1})
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json-rpc")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	defer resp.Body.Close()

	var out struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
			Data    string `json:"data"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("%s: decoding response: %v", method, err)
	}
	if out.Error != nil {
		t.Fatalf("%s: %s %s", method, out.Error.Message, out.Error.Data)
	}
	if result != nil {
		if err := json.Unmarshal(out.Result, result); err != nil {
			t.Fatalf("%s: decoding result: %v", method, err)
		}
	}
}

// testLLD is a trapper LLD rule on the Zabbix server host that has discovered one item, one
// host and one host group.
type testLLD struct {
	RuleID           string
	ItemPrototypeID  string
	HostPrototypeID  string
	GroupPrototype   string // name of the host group prototype
	DiscoveredItemID string
	DiscoveredHostID string
	DiscoveredGroup  string // ID of the discovered host group
}

// createTestLLD creates a trapper LLD rule with an item prototype and a host prototype (with a
// host group prototype), pushes one LLD row to it and waits until the server has discovered
// the item, host and host group. Deleting the rule in cleanup also deletes everything it discovered.
func createTestLLD(t *testing.T, ctx context.Context, client zabbix.Client) testLLD {
	t.Helper()

	suffix := strconv.FormatInt(time.Now().UnixNano(), 36)
	var lld testLLD

	var ids struct {
		ItemIDs []string `json:"itemids"`
		HostIDs []string `json:"hostids"`
	}
	rawCall(t, "discoveryrule.create", map[string]any{
		"hostid": "10084",
		"name":   "Test discovery " + suffix,
		"key_":   "test.discovery[" + suffix + "]",
		"type":   zabbix.ItemTypeTrapper,
	}, &ids)
	lld.RuleID = ids.ItemIDs[0]
	t.Cleanup(func() { rawCall(t, "discoveryrule.delete", []string{lld.RuleID}, nil) })

	rawCall(t, "itemprototype.create", map[string]any{
		"hostid":     "10084",
		"ruleid":     lld.RuleID,
		"name":       "Test prototype {#NAME}",
		"key_":       "test.discovery.item[" + suffix + ",{#NAME}]",
		"type":       zabbix.ItemTypeTrapper,
		"value_type": zabbix.ItemValueTypeText,
	}, &ids)
	lld.ItemPrototypeID = ids.ItemIDs[0]

	groups, err := client.HostGroupGet(ctx, zabbix.HostGroupGetParams{
		GetParams: zabbix.GetParams{Filter: map[string]any{"name": "Zabbix servers"}},
	})
	if err != nil || len(groups) != 1 {
		t.Fatalf("Looking up the Zabbix servers group: groups=%+v err=%v", groups, err)
	}
	lld.GroupPrototype = "test-discovery-{#NAME}"
	rawCall(t, "hostprototype.create", map[string]any{
		"ruleid":          lld.RuleID,
		"host":            "test-discovery-{#NAME}",
		"groupLinks":      []map[string]string{{"groupid": groups[0].GroupID}},
		"groupPrototypes": []map[string]string{{"name": lld.GroupPrototype}},
	}, &ids)
	lld.HostPrototypeID = ids.HostIDs[0]

	push := func() {
		pushTestHistory(t, ctx, client, []zabbix.HistoryPushValue{
			{ItemID: lld.RuleID, Value: `[{"{#NAME}":"` + suffix + `"}]`},
		})
	}
	push()

	// LLD runs asynchronously on the server. Shortly after its start, a server can accept a value without
	// ever processing it, so push it again now and then.
	name := "test-discovery-" + suffix
	deadline := time.Now().Add(60 * time.Second)
	nextPush := time.Now().Add(10 * time.Second)
	for {
		hosts, err := client.HostGet(ctx, zabbix.HostGetParams{
			GetParams:        zabbix.GetParams{Filter: map[string]any{"host": name}},
			SelectHostGroups: []string{"groupid", "name"},
		})
		if err != nil {
			t.Fatal("Host get failed:", err)
		}
		if len(hosts) == 1 {
			lld.DiscoveredHostID = hosts[0].HostID
			for _, g := range hosts[0].HostGroups {
				if g.Name == name {
					lld.DiscoveredGroup = g.GroupID
				}
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("Host %s was not discovered within 60s", name)
		}
		if time.Now().After(nextPush) {
			t.Logf("Host %s is not discovered yet, pushing the value again", name)
			push()
			nextPush = time.Now().Add(10 * time.Second)
		}
		time.Sleep(time.Second)
	}
	if lld.DiscoveredGroup == "" {
		t.Fatalf("Discovered host %s is not in a discovered group %s", lld.DiscoveredHostID, name)
	}

	items, err := client.ItemGet(ctx, zabbix.ItemGetParams{
		GetParams: zabbix.GetParams{Filter: map[string]any{"key_": "test.discovery.item[" + suffix + "," + suffix + "]"}},
	})
	if err != nil || len(items) != 1 {
		t.Fatalf("Discovered item not found: items=%+v err=%v", items, err)
	}
	lld.DiscoveredItemID = items[0].ItemID

	return lld
}

func hasRule(rules []zabbix.ItemDiscoveryRule, ruleID string) bool {
	return slices.ContainsFunc(rules, func(r zabbix.ItemDiscoveryRule) bool { return r.ItemID == ruleID })
}

// sameRules reports whether a and b hold the same LLD rules, in any order.
func sameRules(a, b []zabbix.ItemDiscoveryRule) bool {
	byID := func(x, y zabbix.ItemDiscoveryRule) int { return strings.Compare(x.ItemID, y.ItemID) }
	a, b = slices.Clone(a), slices.Clone(b)
	slices.SortFunc(a, byID)
	slices.SortFunc(b, byID)
	return slices.Equal(a, b)
}

// TestDiscoverySelects checks that the discovery select parameters return data for objects
// that really were discovered. The replacements added in Zabbix 7.4 (selectDiscoveryData,
// selectDiscoveryRules) are only checked on 7.4 and later; the deprecated parameters on all versions.
func TestDiscoverySelects(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("Initial auth failed:", err)
	}
	defer client.Logout(ctx)

	lld := createTestLLD(t, ctx, client)
	newSelects := client.ServerVersion().AtLeast(7, 4)

	t.Run("host", func(t *testing.T) {
		params := zabbix.HostGetParams{
			GetParams:           zabbix.GetParams{Output: []string{"hostid"}},
			HostIDs:             []string{lld.DiscoveredHostID},
			SelectHostDiscovery: "extend",
		}
		if newSelects {
			params.SelectDiscoveryData = "extend"
		}
		hosts, err := client.HostGet(ctx, params)
		if err != nil || len(hosts) != 1 {
			t.Fatalf("Host get failed: hosts=%+v err=%v", hosts, err)
		}
		h := hosts[0]
		if h.HostDiscovery == nil || h.HostDiscovery.ParentHostID != lld.HostPrototypeID || h.HostDiscovery.Host != "test-discovery-{#NAME}" {
			t.Fatalf("hostDiscovery = %+v, want parent_hostid %s", h.HostDiscovery, lld.HostPrototypeID)
		}
		if newSelects && (h.DiscoveryData == nil || *h.DiscoveryData != *h.HostDiscovery) {
			t.Fatalf("discoveryData = %+v, want the same as hostDiscovery %+v", h.DiscoveryData, h.HostDiscovery)
		}
	})

	t.Run("host LLD rules", func(t *testing.T) {
		params := zabbix.HostGetParams{
			GetParams:         zabbix.GetParams{Output: []string{"hostid"}},
			HostIDs:           []string{"10084"},
			SelectDiscoveries: []string{"itemid", "name"},
		}
		if newSelects {
			params.SelectDiscoveryRules = []string{"itemid", "name"}
		}
		hosts, err := client.HostGet(ctx, params)
		if err != nil || len(hosts) != 1 {
			t.Fatalf("Host get failed: hosts=%+v err=%v", hosts, err)
		}
		if !hasRule(hosts[0].Discoveries, lld.RuleID) {
			t.Fatalf("discoveries = %+v, want rule %s", hosts[0].Discoveries, lld.RuleID)
		}
		if newSelects && !sameRules(hosts[0].DiscoveryRules, hosts[0].Discoveries) {
			t.Fatalf("discoveryRules = %+v, want the same as discoveries %+v", hosts[0].DiscoveryRules, hosts[0].Discoveries)
		}
	})

	t.Run("item", func(t *testing.T) {
		params := zabbix.ItemGetParams{
			GetParams:           zabbix.GetParams{Output: []string{"itemid"}},
			ItemIDs:             []string{lld.DiscoveredItemID},
			SelectItemDiscovery: "extend",
		}
		if newSelects {
			params.SelectDiscoveryData = "extend"
		}
		items, err := client.ItemGet(ctx, params)
		if err != nil || len(items) != 1 {
			t.Fatalf("Item get failed: items=%+v err=%v", items, err)
		}
		it := items[0]
		if it.ItemDiscovery == nil || it.ItemDiscovery.ParentItemID != lld.ItemPrototypeID {
			t.Fatalf("itemDiscovery = %+v, want parent_itemid %s", it.ItemDiscovery, lld.ItemPrototypeID)
		}
		if newSelects && (it.DiscoveryData == nil || it.DiscoveryData.ParentItemID != lld.ItemPrototypeID) {
			t.Fatalf("discoveryData = %+v, want parent_itemid %s", it.DiscoveryData, lld.ItemPrototypeID)
		}
	})

	t.Run("host group", func(t *testing.T) {
		params := zabbix.HostGroupGetParams{
			GetParams:            zabbix.GetParams{Output: []string{"groupid"}},
			GroupIDs:             []string{lld.DiscoveredGroup},
			SelectDiscoveryRules: []string{"itemid", "name"},
		}
		if newSelects {
			params.SelectDiscoveryData = "extend"
		} else {
			params.SelectGroupDiscoveries = "extend" // always empty from 7.4 on
		}
		groups, err := client.HostGroupGet(ctx, params)
		if err != nil || len(groups) != 1 {
			t.Fatalf("Host group get failed: groups=%+v err=%v", groups, err)
		}
		g := groups[0]
		if !hasRule(g.DiscoveryRules, lld.RuleID) {
			t.Fatalf("discoveryRules = %+v, want rule %s", g.DiscoveryRules, lld.RuleID)
		}
		got := g.GroupDiscoveries
		if newSelects {
			got = g.DiscoveryData
		}
		if len(got) != 1 || got[0].Name != lld.GroupPrototype || got[0].ParentGroupPrototypeID == "" {
			t.Fatalf("group discovery data = %+v, want one entry for prototype %q", got, lld.GroupPrototype)
		}
	})

	t.Run("template LLD rules", func(t *testing.T) {
		params := zabbix.TemplateGetParams{
			GetParams:         zabbix.GetParams{Output: []string{"templateid"}, Filter: map[string]any{"host": "Linux by Zabbix agent"}},
			SelectDiscoveries: []string{"itemid", "name"},
		}
		if newSelects {
			params.SelectDiscoveryRules = []string{"itemid", "name"}
		}
		templates, err := client.TemplateGet(ctx, params)
		if err != nil || len(templates) != 1 {
			t.Fatalf("Template get failed: templates=%+v err=%v", templates, err)
		}
		tpl := templates[0]
		if len(tpl.Discoveries) == 0 || tpl.Discoveries[0].ItemID == "" || tpl.Discoveries[0].Name == "" {
			t.Fatalf("discoveries = %+v, want the template's LLD rules", tpl.Discoveries)
		}
		if newSelects && !sameRules(tpl.DiscoveryRules, tpl.Discoveries) {
			t.Fatalf("discoveryRules = %+v, want the same as discoveries %+v", tpl.DiscoveryRules, tpl.Discoveries)
		}
	})
}
