package zabbix

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// itemWriteFields are the JSON names item.create accepts. item.update accepts the same ones, except
// hostid, and takes itemid.
var itemWriteFields = []string{
	"hostid", "interfaceid", "name", "key_", "type", "value_type", "status", "delay", "history", "trends", "units",
	"description", "valuemapid", "inventory_link", "timeout", "uuid", "master_itemid", "params", "trapper_hosts",
	"allow_traps", "snmp_oid", "jmx_endpoint", "logtimefmt", "ipmi_sensor", "authtype", "username", "password", "publickey", "privatekey", "url",
	"query_fields", "headers", "posts", "post_type", "request_method", "retrieve_mode", "output_format", "status_codes",
	"follow_redirects", "http_proxy", "verify_host", "verify_peer", "ssl_cert_file", "ssl_key_file", "ssl_key_password",
	"parameters", "query", "time_shift", "lookback_limit", "granularity", "tags", "preprocessing",
}

// TestItemWritesLeaveOutReadOnlyFields sends items with every field set and checks which ones arrive, so
// a field added to Item fails here until itemWriteFields or withoutReadOnly covers it.
func TestItemWritesLeaveOutReadOnlyFields(t *testing.T) {
	var sent []map[string]json.RawMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Params []map[string]json.RawMessage }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decoding the request: %v", err)
		}
		sent = request.Params
		w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"itemids":["1","2"]}}`))
	}))
	t.Cleanup(srv.Close)
	client, err := NewClient(srv.URL, WithAPIToken("token"))
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name string
		call func(context.Context, []Item) (*ItemIDsResult, error)
		skip string // field cleared before the call
		want []string
	}{
		{"create", client.ItemCreate, "ItemID", itemWriteFields},
		{"update", client.ItemUpdate, "", append([]string{"itemid"}, itemWriteFields[1:]...)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			filled := func() []Item {
				items := make([]Item, 2)
				for i := range items {
					fillItemField(reflect.ValueOf(&items[i]).Elem(), 0)
					if tt.skip != "" {
						reflect.ValueOf(&items[i]).Elem().FieldByName(tt.skip).SetZero()
					}
				}
				return items
			}
			items := filled()
			if _, err := tt.call(t.Context(), items); err != nil {
				t.Fatal(err)
			}
			if len(sent) != 2 {
				t.Fatalf("sent %d items, want 2", len(sent))
			}
			want := slices.Sorted(slices.Values(tt.want))
			for i, item := range sent {
				if got := slices.Sorted(maps.Keys(item)); !slices.Equal(got, want) {
					t.Errorf("item %d: sent the fields\n%v, want\n%v", i, got, want)
				}
			}
			if !reflect.DeepEqual(items, filled()) {
				t.Error("the caller's items were changed")
			}
		})
	}
}

// TestItemSelectsHaveResultFields checks that Item has a field for the result of every select parameter
// of ItemGet: the decoder drops results without one, silently.
func TestItemSelectsHaveResultFields(t *testing.T) {
	results := jsonNames(reflect.TypeFor[Item]())
	for _, name := range jsonNames(reflect.TypeFor[ItemGetParams]()) {
		key, ok := strings.CutPrefix(name, "select")
		if !ok {
			continue
		}
		if !slices.ContainsFunc(results, func(r string) bool { return strings.EqualFold(r, key) }) {
			t.Errorf("Item has no field for the result of %s", name)
		}
	}
}

// fillItemField sets v and everything in it to a non-zero value, down to a few levels: types can contain themselves.
func fillItemField(v reflect.Value, depth int) {
	if depth > 4 {
		return
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString("1")
	case reflect.Int, reflect.Int64:
		v.SetInt(1)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fillItemField(v.Elem(), depth+1)
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fillItemField(v.Index(0), depth+1)
	case reflect.Struct:
		for i := range v.NumField() {
			fillItemField(v.Field(i), depth+1)
		}
	}
}
