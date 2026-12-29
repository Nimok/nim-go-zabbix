//go:build integration

package zabbix_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// The tags filter, the inheritedTags flag and selectInheritedTags are new in Zabbix 8.0.
// Older servers ignore both parameters, so these tests only run on 8.0+.

func newAuthenticatedClient(t *testing.T) zabbix.Client {
	t.Helper()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("Initial auth failed:", err)
	}
	return client
}

func TestItemGetInheritedTags(t *testing.T) {
	ctx := context.Background()
	client := newAuthenticatedClient(t)
	if !client.ServerVersion().AtLeast(8, 0) {
		t.Skipf("inheritedTags is new in Zabbix 8.0; server is %s", client.ServerVersion())
	}

	templates, err := client.TemplateGet(ctx, zabbix.TemplateGetParameters{
		GetParameters: zabbix.GetParameters{
			Filter: map[string]any{"host": "Zabbix server health"},
		},
	})
	if err != nil || len(templates) != 1 {
		t.Fatalf("template lookup: got %d templates, err %v", len(templates), err)
	}
	templateID := templates[0].TemplateID

	hostTag := zabbix.Tag{Tag: "nimgo-inherited", Value: "host"}
	hostResp, err := client.HostCreate(ctx, []zabbix.Host{{
		Host:      "test-host-inherited-tags",
		Groups:    []zabbix.HostGroup{{GroupID: "2"}},
		Tags:      []zabbix.Tag{hostTag},
		Templates: []zabbix.Template{{TemplateID: templateID}},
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

	itemResp, err := client.ItemCreate(ctx, zabbix.ItemCreateParams{Item: zabbix.Item{
		HostID:    hostID,
		Name:      "inherited tags",
		Key:       "test.inherited.tags",
		Type:      new(zabbix.ItemTypeTrapper),
		ValueType: new(zabbix.ItemValueTypeText),
		Tags:      []zabbix.Tag{{Tag: "component", Value: "test"}},
	}})
	if err != nil {
		t.Fatal("item create failed:", err)
	}
	itemID := itemResp.ItemIDs[0]

	wantHostTag := zabbix.InheritedTag{Tag: hostTag.Tag, Value: hostTag.Value, Object: 1, ObjectID: hostID}

	t.Run("select on host item", func(t *testing.T) {
		items, err := client.ItemGet(ctx, zabbix.ItemGetParams{
			ItemIDs:             []string{itemID},
			SelectInheritedTags: "extend",
		})
		if err != nil || len(items) != 1 {
			t.Fatalf("item get: got %d items, err %v", len(items), err)
		}
		if got := items[0].InheritedTags; !slices.Equal(got, []zabbix.InheritedTag{wantHostTag}) {
			t.Fatalf("InheritedTags = %+v, want only %+v", got, wantHostTag)
		}
	})

	t.Run("select on template item", func(t *testing.T) {
		items, err := client.ItemGet(ctx, zabbix.ItemGetParams{
			GetParameters:       zabbix.GetParameters{Limit: 1},
			HostIDs:             []string{hostID},
			Inherited:           new(true),
			SelectInheritedTags: "extend",
		})
		if err != nil || len(items) != 1 {
			t.Fatalf("item get: got %d items, err %v", len(items), err)
		}
		got := items[0].InheritedTags
		if !slices.Contains(got, wantHostTag) {
			t.Fatalf("InheritedTags = %+v, want host tag %+v", got, wantHostTag)
		}
		if !slices.ContainsFunc(got, func(tag zabbix.InheritedTag) bool {
			return tag.Object == 0 && tag.ObjectID == templateID
		}) {
			t.Fatalf("InheritedTags = %+v, want a tag from template %s", got, templateID)
		}
	})

	t.Run("filter", func(t *testing.T) {
		get := func(inherited *bool) []zabbix.Item {
			t.Helper()
			items, err := client.ItemGet(ctx, zabbix.ItemGetParams{
				ItemIDs:       []string{itemID},
				Tags:          []zabbix.ItemGetTag{{Tag: hostTag.Tag}},
				InheritedTags: inherited,
			})
			if err != nil {
				t.Fatal("item get failed:", err)
			}
			return items
		}

		// The tag is only on the host, so it matches the item only when inherited tags count.
		if items := get(nil); len(items) != 0 {
			t.Fatalf("without InheritedTags: got %d items, want 0", len(items))
		}
		if items := get(new(true)); len(items) != 1 || items[0].ItemID != itemID {
			t.Fatalf("with InheritedTags: got %+v, want item %s", items, itemID)
		}
	})
}

func TestTemplateGetInheritedTags(t *testing.T) {
	ctx := context.Background()
	client := newAuthenticatedClient(t)
	if !client.ServerVersion().AtLeast(8, 0) {
		t.Skipf("inheritedTags is new in Zabbix 8.0; server is %s", client.ServerVersion())
	}

	// The client has no template.create yet (#33), so the templates are set up over raw JSON-RPC.
	api := newRawAPI(t)
	suffix := time.Now().Format("20060102150405.000000")
	parentTag := zabbix.Tag{Tag: "nimgo-inherited", Value: "parent"}

	parentID := api.createTemplate(t, map[string]any{
		"host":   "test-inherited-parent " + suffix,
		"groups": []map[string]string{{"groupid": "1"}},
		"tags":   []zabbix.Tag{parentTag},
	})
	childID := api.createTemplate(t, map[string]any{
		"host":      "test-inherited-child " + suffix,
		"groups":    []map[string]string{{"groupid": "1"}},
		"tags":      []zabbix.Tag{{Tag: "own", Value: "child"}},
		"templates": []map[string]string{{"templateid": parentID}},
	})

	t.Run("select", func(t *testing.T) {
		templates, err := client.TemplateGet(ctx, zabbix.TemplateGetParameters{
			TemplateIDs:         []string{childID},
			SelectInheritedTags: "extend",
		})
		if err != nil || len(templates) != 1 {
			t.Fatalf("template get: got %d templates, err %v", len(templates), err)
		}
		want := []zabbix.InheritedTag{{Tag: parentTag.Tag, Value: parentTag.Value, Object: 0, ObjectID: parentID}}
		if got := templates[0].InheritedTags; !slices.Equal(got, want) {
			t.Fatalf("InheritedTags = %+v, want %+v", got, want)
		}
	})

	t.Run("filter", func(t *testing.T) {
		get := func(inherited bool) []string {
			t.Helper()
			templates, err := client.TemplateGet(ctx, zabbix.TemplateGetParameters{
				TemplateIDs:   []string{parentID, childID},
				Tags:          []map[string]string{{"tag": parentTag.Tag}},
				InheritedTags: inherited,
			})
			if err != nil {
				t.Fatal("template get failed:", err)
			}
			var ids []string
			for _, tpl := range templates {
				ids = append(ids, tpl.TemplateID)
			}
			slices.Sort(ids)
			return ids
		}

		if got := get(false); !slices.Equal(got, []string{parentID}) {
			t.Fatalf("without InheritedTags: got %v, want only the parent %s", got, parentID)
		}
		want := []string{parentID, childID}
		slices.Sort(want)
		if got := get(true); !slices.Equal(got, want) {
			t.Fatalf("with InheritedTags: got %v, want %v", got, want)
		}
	})
}

// rawAPI calls the Zabbix API directly, for setup the client doesn't cover yet.
type rawAPI struct{ token string }

func newRawAPI(t *testing.T) *rawAPI {
	t.Helper()
	var token string
	(&rawAPI{}).call(t, "user.login", map[string]string{"username": user, "password": passwd}, &token)
	api := &rawAPI{token: token}
	t.Cleanup(func() { api.call(t, "user.logout", []string{}, nil) })
	return api
}

func (a *rawAPI) createTemplate(t *testing.T, params map[string]any) string {
	t.Helper()
	var resp struct {
		TemplateIDs []string `json:"templateids"`
	}
	a.call(t, "template.create", params, &resp)
	id := resp.TemplateIDs[0]
	t.Cleanup(func() { a.call(t, "template.delete", []string{id}, nil) })
	return id
}

func (a *rawAPI) call(t *testing.T, method string, params, result any) {
	t.Helper()
	if err := a.try(method, params, result); err != nil {
		t.Fatal(err)
	}
}

// try is call for requests that may fail.
func (a *rawAPI) try(method string, params, result any) error {
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method, "params": params, "id": 1})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json-rpc")
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", method, err)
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
		return fmt.Errorf("%s: decode: %w", method, err)
	}
	if out.Error != nil {
		return fmt.Errorf("%s: %s %s", method, out.Error.Message, out.Error.Data)
	}
	if result != nil {
		if err := json.Unmarshal(out.Result, result); err != nil {
			return fmt.Errorf("%s: decode result: %w", method, err)
		}
	}
	return nil
}
