package zabbix

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// sentParams returns the params of the request that call makes.
func sentParams(t *testing.T, call func(Client) error) json.RawMessage {
	t.Helper()
	var request struct{ Params json.RawMessage }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"hostids":["1"]}}`))
	}))
	defer srv.Close()
	client, err := NewClient(srv.URL, WithAPIToken("token"))
	if err != nil {
		t.Fatal(err)
	}
	if err := call(client); err != nil {
		t.Fatal(err)
	}
	return request.Params
}

func hostCreate(t *testing.T, hosts []Host) string {
	return string(sentParams(t, func(c Client) error { _, err := c.HostCreate(t.Context(), hosts); return err }))
}

func hostUpdate(t *testing.T, hosts []Host) string {
	return string(sentParams(t, func(c Client) error { _, err := c.HostUpdate(t.Context(), hosts); return err }))
}

// TestHostWritesCleanEveryHost checks that what the server would reject is left out of every host in
// the list, not only the first, and that the caller's hosts stay as they are.
func TestHostWritesCleanEveryHost(t *testing.T) {
	hosts := func() []Host {
		var hosts []Host
		for _, id := range []string{"1", "2"} {
			hosts = append(hosts, Host{HostID: id, InventoryMode: new(InventoryDisabled), Inventory: &Inventory{},
				Interfaces: []HostInterface{{InterfaceID: id, Error: "Connection refused"}},
				Macros:     []Macro{{HostMacroID: id, Macro: "{$A}"}}})
		}
		return hosts
	}
	clean := func(id, macroID string) string {
		return `{"hostid":"` + id + `","inventory_mode":-1,"interfaces":[{"interfaceid":"` + id +
			`","hostid":"","type":0,"ip":"","dns":"","port":"","useip":0,"main":0,"details":{"version":0}}],"macros":[{` + macroID + `"macro":"{$A}"}]}`
	}
	for _, tt := range []struct {
		name string
		send func(*testing.T, []Host) string
		want string
	}{
		{"create", hostCreate, "[" + clean("1", "") + "," + clean("2", "") + "]"},
		{"update", hostUpdate, "[" + clean("1", `"hostmacroid":"1",`) + "," + clean("2", `"hostmacroid":"2",`) + "]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			given := hosts()
			if got := tt.send(t, given); got != tt.want {
				t.Errorf("sent %s\nwant %s", got, tt.want)
			}
			if !reflect.DeepEqual(given, hosts()) {
				t.Errorf("the caller's hosts changed to %+v", given)
			}
		})
	}
}
