package zabbix

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// TestUpdateFieldsCanBeCleared checks that no settable number, text or list of an update struct drops
// its 0 or empty value: on update a missing field means "unchanged", so it could never be set back.
func TestUpdateFieldsCanBeCleared(t *testing.T) {
	const (
		readOnly = "read-only"
		noZero   = "0 is not a valid value"
		noEmpty  = "the server rejects an empty value"
		id       = "an ID; \"0\" unlinks it where that is allowed"

		noTimeout = "the server clears it when CustomTimeouts is disabled, and rejects an empty value otherwise"
	)
	exempt := map[string]string{ // fields that may leave out their 0 or empty value
		"Host.Flags": readOnly, "Host.MaintenanceFrom": readOnly, "Host.MaintenanceStatus": readOnly,
		"Host.MaintenanceType": readOnly, "Host.ActiveAvailable": readOnly, "Host.HostGroups": readOnly,
		"Host.DiscoveryRules": readOnly, "Host.Discoveries": readOnly, "Host.ParentTemplates": readOnly,
		"Host.Items": readOnly, "Host.Triggers": readOnly, "Host.Graphs": readOnly, "Host.HTTPTests": readOnly,
		"HostInterface.Hosts": readOnly, "HostInterface.Items": readOnly,
		"Host.IPMIPrivilege": noZero, "Host.TLSConnect": noZero, "Host.TLSAccept": noZero,
		"Item.Flags": readOnly, "Item.State": readOnly, "Item.LastClock": readOnly, "Item.LastNs": readOnly,
		"Item.Interfaces": readOnly, "Item.InheritedTags": readOnly, "Item.Hosts": readOnly, "Item.Triggers": readOnly,
		"Maintenance.ActiveSince": "0 is valid, but means a start in 1970", "Maintenance.ActiveTill": noZero,
		"Maintenance.ReturnedHostGroups": readOnly,

		"Host.HostID": id, "Host.ProxyID": id, "Host.ProxyGroupID": id, "Host.MaintenanceID": readOnly, "Host.AssignedProxyID": readOnly,
		"Host.Host": noEmpty, "Host.Name": "to reset it, set it to Host",
		"Host.TLSPSKIdentity": noEmpty, "Host.TLSPSK": noEmpty,
		"HostInterface.InterfaceID": id, "HostInterface.Available": readOnly, "HostInterface.DisableUntil": readOnly,
		"HostInterface.Error": readOnly, "HostInterface.ErrorsFrom": readOnly, "Macro.HostMacroID": id,
		"InterfaceDetails.Community": noEmpty, "InterfaceDetails.MaxRepetitions": noEmpty, "InterfaceDetails.Retries": noEmpty,
		"Item.ItemID": id, "Item.HostID": id, "Item.InterfaceID": id, "Item.ValueMapID": id, "Item.MasterItemID": id,
		"Item.Name": noEmpty, "Item.Key": noEmpty, "Item.Delay": noEmpty, "Item.History": noEmpty, "Item.Trends": noEmpty,
		"Item.UUID": noEmpty, "Item.Params": noEmpty, "Item.SNMPOID": noEmpty, "Item.JMXEndpoint": noEmpty, "Item.PublicKey": noEmpty, "Item.PrivateKey": noEmpty,
		"Item.URL": noEmpty, "Item.TimeShift": noEmpty, "Item.LookbackLimit": noEmpty, "Item.Granularity": noEmpty,
		"Item.Error": readOnly, "Item.TemplateID": readOnly, "Item.LastValue": readOnly, "Item.PrevValue": readOnly,
		"Maintenance.MaintenanceID": id, "Maintenance.Name": noEmpty,

		"Proxy.ProxyID": id, "Proxy.ProxyGroupID": id, "Proxy.Name": noEmpty, "Proxy.Address": noEmpty, "Proxy.Port": noEmpty,
		"Proxy.LocalAddress": "the server clears it when the proxy leaves its group", "Proxy.LocalPort": noEmpty,
		"Proxy.TLSConnect": noZero, "Proxy.TLSAccept": noZero, "Proxy.TLSPSKIdentity": noEmpty, "Proxy.TLSPSK": noEmpty,
		"Proxy.TimeoutZabbixAgent": noTimeout, "Proxy.TimeoutSimpleCheck": noTimeout, "Proxy.TimeoutSNMPAgent": noTimeout,
		"Proxy.TimeoutExternalCheck": noTimeout, "Proxy.TimeoutDBMonitor": noTimeout, "Proxy.TimeoutHTTPAgent": noTimeout,
		"Proxy.TimeoutSSHAgent": noTimeout, "Proxy.TimeoutTelnetAgent": noTimeout, "Proxy.TimeoutScript": noTimeout,
		"Proxy.TimeoutBrowser": noTimeout, "Proxy.TimeoutTelemetryQuery": noTimeout,
		"Proxy.LastAccess": readOnly, "Proxy.Version": readOnly, "Proxy.Compatibility": readOnly, "Proxy.State": readOnly,
		"Proxy.AssignedHosts": readOnly,
		"Token.TokenID":       id, "Token.UserID": "can't be changed", "Token.Name": noEmpty, "Token.Token": readOnly, "Token.LastAccess": readOnly,
		"Template.TemplateID": id, "Template.Host": noEmpty, "Template.Name": noEmpty, "Template.UUID": noEmpty,
		"Template.InheritedTags": readOnly, "Template.TemplateGroups": readOnly, "Template.ParentTemplates": readOnly,
		"Template.ChildTemplates": readOnly, "Template.Hosts": readOnly, "Template.Items": readOnly, "Template.Triggers": readOnly,
		"Template.Graphs": readOnly, "Template.HTTPTests": readOnly, "Template.Dashboards": readOnly, "Template.ValueMaps": readOnly,
		"Template.DiscoveryRules": readOnly, "Template.Discoveries": readOnly,
	}
	for _, v := range []any{Host{}, HostInterface{}, InterfaceDetails{}, Inventory{}, Item{}, Macro{}, Maintenance{},
		Proxy{}, ProxyAPM{}, Token{}, Template{}} {
		typ := reflect.TypeOf(v)
		for i := range typ.NumField() {
			f := typ.Field(i)
			name := typ.Name() + "." + f.Name
			_, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
			drops := false
			switch f.Type.Kind() {
			case reflect.Int, reflect.Int64:
				drops = opts != ""
			case reflect.String, reflect.Slice:
				drops = strings.Contains(opts, "omitempty")
			}
			_, ok := exempt[name]
			if drops && !ok {
				t.Errorf("%s leaves out its zero value, so an update can't set it back: make a number or text a pointer, or tag a list omitzero", name)
			}
			if !drops && ok {
				t.Errorf("%s no longer needs its exemption", name)
			}
		}
	}
}

// TestUpdateRequestFields checks what is sent for unset fields and for cleared ones.
func TestUpdateRequestFields(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value any
		want  string
	}{
		{"unset item", Item{ItemID: "1"}, `{"itemid":"1"}`},
		{"unset maintenance", maintenancesToSend([]Maintenance{{MaintenanceID: "1"}}), `[{"maintenanceid":"1"}]`},
		{"unset host", Host{HostID: "1"}, `{"hostid":"1"}`},
		{"unset proxy", Proxy{ProxyID: "1"}, `{"proxyid":"1"}`},
		{"unset token", Token{TokenID: "1"}, `{"tokenid":"1"}`},
		{"unset template", Template{TemplateID: "1"}, `{"templateid":"1"}`},
		{"cleared item", Item{ItemID: "1", Tags: []Tag{}, Description: new(""), RequestMethod: new(ItemRequestMethodGET)},
			`{"itemid":"1","description":"","request_method":0,"tags":[]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("sent %s, want %s", got, tt.want)
			}
		})
	}
}
