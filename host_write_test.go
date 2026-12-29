package zabbix

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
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

// fill returns a T with every field set to a value that would be sent: numbers and text to "1" or 1,
// pointers to a zero value and lists to one zero element. Fields tagged json:"-" stay unset.
func fill[T any]() T {
	var v T
	s := reflect.ValueOf(&v).Elem()
	for i := range s.NumField() {
		f := s.Field(i)
		if s.Type().Field(i).Tag.Get("json") == "-" {
			continue
		}
		switch f.Kind() {
		case reflect.String:
			f.SetString("1")
		case reflect.Int, reflect.Int64:
			f.SetInt(1)
		case reflect.Pointer:
			f.Set(reflect.New(f.Type().Elem()))
		case reflect.Slice:
			f.Set(reflect.MakeSlice(f.Type(), 1, 1))
		}
	}
	return v
}

func sortedKeys(t *testing.T, object json.RawMessage) []string {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(object, &m); err != nil {
		t.Fatalf("%v in %s", err, object)
	}
	return slices.Sorted(maps.Keys(m))
}

// TestHostWritesLeaveOutReadOnlyFields sends hosts and interfaces with every field set, and checks that
// only the ones the server lets a client set are in the request.
func TestHostWritesLeaveOutReadOnlyFields(t *testing.T) {
	settable := []string{"description", "groups", "host", "hostid", "interfaces", "inventory", "inventory_mode",
		"ipmi_authtype", "ipmi_password", "ipmi_privilege", "ipmi_username", "macros", "monitored_by", "name",
		"proxy_groupid", "proxyid", "status", "tags", "templates", "tls_accept", "tls_connect", "tls_issuer",
		"tls_psk", "tls_psk_identity", "tls_subject"}
	settableInterface := []string{"details", "dns", "hostid", "interfaceid", "ip", "main", "port", "type", "useip"}

	host := fill[Host]()
	host.Interfaces = []HostInterface{fill[HostInterface]()}
	for name, send := range map[string]func(*testing.T, []Host) string{"create": hostCreate, "update": hostUpdate} {
		t.Run(name, func(t *testing.T) {
			var sent []json.RawMessage
			if err := json.Unmarshal([]byte(send(t, []Host{host})), &sent); err != nil {
				t.Fatal(err)
			}
			if got := sortedKeys(t, sent[0]); !slices.Equal(got, settable) {
				t.Errorf("sent the host fields %q\nwant %q", got, settable)
			}
			var h struct{ Interfaces []json.RawMessage }
			if err := json.Unmarshal(sent[0], &h); err != nil {
				t.Fatal(err)
			}
			if got := sortedKeys(t, h.Interfaces[0]); !slices.Equal(got, settableInterface) {
				t.Errorf("sent the interface fields %q\nwant %q", got, settableInterface)
			}
		})
	}

	t.Run("massadd", func(t *testing.T) {
		given := HostMassAddParams{Hosts: []Host{host}, Interfaces: host.Interfaces}
		var sent struct{ Hosts, Interfaces []json.RawMessage }
		if err := json.Unmarshal(sentParams(t, func(c Client) error { _, err := c.HostMassAdd(t.Context(), given); return err }), &sent); err != nil {
			t.Fatal(err)
		}
		if got := sortedKeys(t, sent.Hosts[0]); !slices.Equal(got, []string{"hostid"}) {
			t.Errorf("sent the host fields %q, want only hostid", got)
		}
		if got := sortedKeys(t, sent.Interfaces[0]); !slices.Equal(got, settableInterface) {
			t.Errorf("sent the interface fields %q\nwant %q", got, settableInterface)
		}
		if given.Hosts[0].Flags == 0 || given.Interfaces[0].Items == nil {
			t.Error("HostMassAdd() changed the caller's parameters")
		}
	})
}

// TestHostWritesSendOnlyIDsOfGroupsAndTemplates passes groups and templates with every property set, as
// the Get methods return them. The server accepts nothing but the ID.
func TestHostWritesSendOnlyIDsOfGroupsAndTemplates(t *testing.T) {
	group, template := fill[HostGroup](), fill[Template]()
	const ids = `"groups":[{"groupid":"1"}],"templates":[{"templateid":"1"}]`
	host := Host{HostID: "5", Groups: []HostGroup{group}, Templates: []Template{template}}
	for name, send := range map[string]func(*testing.T, []Host) string{"create": hostCreate, "update": hostUpdate} {
		if got, want := send(t, []Host{host}), `[{"hostid":"5",`+ids+`}]`; got != want {
			t.Errorf("%s sent %s, want %s", name, got, want)
		}
	}
	massAdd := HostMassAddParams{Hosts: []Host{{HostID: "5"}}, Groups: host.Groups, Templates: host.Templates}
	got := string(sentParams(t, func(c Client) error { _, err := c.HostMassAdd(t.Context(), massAdd); return err }))
	if want := `{"hosts":[{"hostid":"5"}],` + ids + `}`; got != want {
		t.Errorf("massadd sent %s, want %s", got, want)
	}
	if !reflect.DeepEqual(host.Groups[0], group) || !reflect.DeepEqual(host.Templates[0], template) {
		t.Error("the caller's groups or templates changed")
	}

	// In an update nil means "unchanged" and an empty list "remove all".
	if got, want := hostUpdate(t, []Host{{HostID: "5"}, {HostID: "6", Templates: []Template{}}}), `[{"hostid":"5"},{"hostid":"6","templates":[]}]`; got != want {
		t.Errorf("update sent %s, want %s", got, want)
	}
}

// TestHostSelectsHaveResultFields checks that every select parameter has a field that receives its
// result. The decoder drops data without a field, without an error.
func TestHostSelectsHaveResultFields(t *testing.T) {
	renamed := map[string]string{"selectHostGroups": "hostgroups"}
	for _, tt := range []struct{ params, result reflect.Type }{
		{reflect.TypeFor[HostGetParams](), reflect.TypeFor[Host]()},
		{reflect.TypeFor[HostGroupGetParams](), reflect.TypeFor[HostGroup]()},
		{reflect.TypeFor[HostInterfaceGetParams](), reflect.TypeFor[HostInterface]()},
	} {
		results := jsonNames(tt.result)
		for _, name := range jsonNames(tt.params) {
			relation, ok := strings.CutPrefix(name, "select")
			if !ok {
				continue
			}
			key := renamed[name]
			if key == "" {
				key = strings.ToLower(relation[:1]) + relation[1:]
			}
			if !slices.Contains(results, key) {
				t.Errorf("%s offers %s, but %s has no field for %q", tt.params.Name(), name, tt.result.Name(), key)
			}
		}
	}
}

// TestHostUpdateRejectsForeignInterfaces checks that an interface of another host is reported. The
// server deletes the interfaces of the updated host for it, without an error.
func TestHostUpdateRejectsForeignInterfaces(t *testing.T) {
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"hostids":["1"]}}`))
	}))
	defer srv.Close()
	client, err := NewClient(srv.URL, WithAPIToken("token"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		i    HostInterface
		ok   bool
	}{
		{"own", HostInterface{InterfaceID: "7", HostID: "1"}, true},
		{"without its host", HostInterface{InterfaceID: "7"}, true},
		{"copy", HostInterface{HostID: "2"}, true},
		{"of another host", HostInterface{InterfaceID: "7", HostID: "2"}, false},
	} {
		requests = 0
		_, err := client.HostUpdate(t.Context(), []Host{{HostID: "5"}, {HostID: "1", Interfaces: []HostInterface{tt.i}}})
		if ok := err == nil; ok != tt.ok || (requests > 0) != tt.ok {
			t.Errorf("%s: HostUpdate() error %v after %d requests, want success %v", tt.name, err, requests, tt.ok)
		}
	}
}
