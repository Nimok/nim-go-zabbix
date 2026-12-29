//go:build integration

package zabbix_test

import (
	"encoding/json"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// TestHostUpdateKeepsSecretMacro changes one macro of a host the way HostUpdate requires, by sending
// back every macro from HostGet, and checks that the host's secret macro survives it (#85). The server
// never returns a secret macro's value, so it can't be sent back.
func TestHostUpdateKeepsSecretMacro(t *testing.T) {
	client, api := newClearClient(t)
	ctx := t.Context()
	name := "test-secret-macro-" + time.Now().Format("20060102150405.000000")

	created, err := client.HostCreate(ctx, []zabbix.Host{{
		Host:   name,
		Groups: []zabbix.HostGroup{{GroupID: "2"}},
		Macros: []zabbix.Macro{
			{Macro: "{$PLAIN}", Value: new("old"), Description: new("keep me?")},
			{Macro: "{$SECRET}", Value: new("hush"), Type: new(zabbix.MacroTypeSecret)},
			{Macro: "{$VAULT}", Value: new("secret/zabbix:password"), Type: new(zabbix.MacroTypeVault)},
		},
	}})
	if err != nil {
		t.Fatalf("HostCreate() error: %v", err)
	}
	hostID := created.HostIDs[0]
	t.Cleanup(func() { api.call(t, "host.delete", created.HostIDs, nil) })

	getMacros := func() (list []zabbix.Macro, byName map[string]*zabbix.Macro) {
		t.Helper()
		hosts, err := client.HostGet(ctx, zabbix.HostGetParameters{GetParams: zabbix.GetParams{Output: []string{"hostid"}},
			HostIDs: []string{hostID}, SelectMacros: zabbix.SelectExtendedOutput})
		if err != nil || len(hosts) != 1 || len(hosts[0].Macros) != 3 {
			t.Fatalf("HostGet() = %+v, error %v; want 1 host with 3 macros", hosts, err)
		}
		list, byName = hosts[0].Macros, map[string]*zabbix.Macro{}
		for i := range list {
			byName[list[i].Macro] = &list[i]
		}
		return list, byName
	}

	macros, before := getMacros()
	if secret := before["{$SECRET}"]; secret.Value != nil || secret.Type == nil || *secret.Type != zabbix.MacroTypeSecret {
		t.Errorf("HostGet() secret macro has value %v and type %v, want no value and type %d", deref(secret.Value), deref(secret.Type), zabbix.MacroTypeSecret)
	}
	before["{$PLAIN}"].Value, before["{$PLAIN}"].Description = new("new"), new("")
	if _, err := client.HostUpdate(ctx, []zabbix.Host{{HostID: hostID, Macros: macros}}); err != nil {
		t.Fatalf("HostUpdate() with the macros from HostGet: %v", err)
	}
	_, after := getMacros()
	for macro, want := range before {
		got := after[macro]
		if got == nil || got.HostMacroID != want.HostMacroID || deref(got.Value) != deref(want.Value) ||
			deref(got.Type) != deref(want.Type) || deref(got.Description) != deref(want.Description) {
			g, _ := json.Marshal(got)
			w, _ := json.Marshal(want)
			t.Errorf("%s after the update is %s, want %s", macro, g, w)
		}
	}
	if plain, secret := resolveMacros(t, api, hostID, "new"); plain != "new" || secret != "hush" {
		t.Errorf("the server resolves {$PLAIN} to %q and {$SECRET} to %q, want new and hush", plain, secret)
	}

	// Without its ID the secret would be replaced, so the server must refuse instead of storing "".
	after["{$SECRET}"].HostMacroID = ""
	if _, err := client.HostUpdate(ctx, []zabbix.Host{{HostID: hostID, Macros: []zabbix.Macro{*after["{$SECRET}"]}}}); err == nil {
		t.Error("HostUpdate() with a secret macro without ID and value: no error, want the server's")
	}

	// Copying the macros to a new host works once the secret has a value.
	copied, _ := getMacros()
	clone := zabbix.Host{Host: name + "-copy", Groups: []zabbix.HostGroup{{GroupID: "2"}}, Macros: copied}
	if _, err := client.HostCreate(ctx, []zabbix.Host{clone}); err == nil {
		t.Error("HostCreate() with a secret macro without a value: no error, want the server's")
	}
	for i := range copied {
		if copied[i].Macro == "{$SECRET}" {
			copied[i].Value = new("hush")
		}
	}
	cloned, err := client.HostCreate(ctx, []zabbix.Host{clone})
	if err != nil {
		t.Fatalf("HostCreate() with the macros from HostGet: %v", err)
	}
	t.Cleanup(func() { api.call(t, "host.delete", cloned.HostIDs, nil) })
	if copied[0].HostMacroID == "" {
		t.Error("HostCreate() changed the caller's macros")
	}
	if _, err := client.HostUpdate(ctx, []zabbix.Host{{HostID: cloned.HostIDs[0], Macros: []zabbix.Macro{}}}); err != nil {
		t.Fatalf("HostUpdate() removing the macros: %v", err)
	}
	if _, err := client.HostMassAdd(ctx, zabbix.HostMassAddParams{Hosts: []zabbix.Host{{HostID: cloned.HostIDs[0]}}, Macros: copied}); err != nil {
		t.Errorf("HostMassAdd() with the macros from HostGet: %v", err)
	}
}

// resolveMacros returns what the server resolves the host's {$PLAIN} and {$SECRET} macros to, since
// the API never returns a secret macro's value. The server reads its configuration with a delay, so it
// waits until {$PLAIN} is wantPlain.
func resolveMacros(t *testing.T, api *rawAPI, hostID, wantPlain string) (plain, secret string) {
	t.Helper()
	const webhook, onHost = 5, 2 // script type and scope
	var script struct{ ScriptIDs []string }
	api.call(t, "script.create", map[string]any{"name": "test-resolve-macros-" + hostID, "type": webhook, "scope": onHost, "command": "return value",
		"parameters": []any{map[string]any{"name": "plain", "value": "{$PLAIN}"}, map[string]any{"name": "secret", "value": "{$SECRET}"}}}, &script)
	t.Cleanup(func() { api.call(t, "script.delete", script.ScriptIDs, nil) })

	var err error
	for deadline := time.Now().Add(90 * time.Second); time.Now().Before(deadline); time.Sleep(time.Second) {
		var result struct{ Value string }
		// Fails until the server knows the host.
		if err = api.try("script.execute", map[string]any{"scriptid": script.ScriptIDs[0], "hostid": hostID}, &result); err != nil {
			continue
		}
		var got struct{ Plain, Secret string }
		if err := json.Unmarshal([]byte(result.Value), &got); err != nil {
			t.Fatalf("script returned %q: %v", result.Value, err)
		}
		if plain, secret = got.Plain, got.Secret; plain == wantPlain {
			return plain, secret
		}
	}
	t.Fatalf("the server did not resolve {$PLAIN} to %q in time; last value %q, last error %v", wantPlain, plain, err)
	return "", ""
}
