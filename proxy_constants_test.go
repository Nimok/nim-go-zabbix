package zabbix

import (
	"reflect"
	"testing"
)

// TestProxyTokenAndLogConstants checks the values of the constants against the Zabbix ones.
func TestProxyTokenAndLogConstants(t *testing.T) {
	for _, tt := range []struct {
		name      string
		got, want []int
	}{
		{"ProxyOperatingMode", []int{int(ProxyOperatingModeActive), int(ProxyOperatingModePassive)}, []int{0, 1}},
		{"ProxyCustomTimeouts", []int{int(ProxyCustomTimeoutsDisabled), int(ProxyCustomTimeoutsEnabled)}, []int{0, 1}},
		{"ProxyState", []int{int(ProxyStateUnknown), int(ProxyStateOffline), int(ProxyStateOnline)}, []int{0, 1, 2}},
		{"ProxyCompatibility", []int{int(ProxyCompatibilityUndefined), int(ProxyCompatibilityCurrent), int(ProxyCompatibilityOutdated),
			int(ProxyCompatibilityUnsupported)}, []int{0, 1, 2, 3}},
		{"ProxyAPMDataCollectionStatus", []int{int(ProxyAPMDataCollectionDisabled), int(ProxyAPMDataCollectionEnabled)}, []int{0, 1}},
		{"ProxyAPMSignalType", []int{int(ProxyAPMSignalTraces), int(ProxyAPMSignalMetrics), int(ProxyAPMSignalLogs)}, []int{0, 1, 2}},
		{"TokenStatus", []int{int(TokenStatusEnabled), int(TokenStatusDisabled)}, []int{0, 1}},
		{"InheritedTagObject", []int{int(InheritedTagObjectTemplate), int(InheritedTagObjectHost)}, []int{0, 1}},
		{"LogSeverity", []int{int(LogSeverityDefault), int(LogSeverityInformation), int(LogSeverityWarning), int(LogSeverityError),
			int(LogSeverityFailureAudit), int(LogSeveritySuccessAudit), int(LogSeverityCritical), int(LogSeverityVerbose)},
			[]int{0, 1, 2, 4, 7, 8, 9, 10}},
	} {
		if !reflect.DeepEqual(tt.got, tt.want) {
			t.Errorf("%s constants = %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

// TestTypedFieldsDecode checks that the numbers the server returns as strings decode into the typed fields.
func TestTypedFieldsDecode(t *testing.T) {
	client := cannedClient(t, map[string]string{
		"proxy.get": `[{"operating_mode":"0","custom_timeouts":"1","compatibility":"2","state":"2","description":"",
			"apm":{"data_collection_status":"1","additional_resource_attributes":[{"key":"a","value":"","signal_type":"2"}]}}]`,
		"history.get":  `[{"severity":"7","value":"x"},{"value":"y"}]`,
		"template.get": `[{"vendor_name":"","inheritedTags":[{"tag":"a","value":"b","object":"1","objectid":"5"}]}]`,
	})
	proxies, err := client.ProxyGet(t.Context(), ProxyGetParams{})
	if err != nil {
		t.Fatal(err)
	}
	wantProxies := []Proxy{{OperatingMode: new(ProxyOperatingModeActive), CustomTimeouts: new(ProxyCustomTimeoutsEnabled),
		Compatibility: ProxyCompatibilityOutdated, State: ProxyStateOnline, Description: new(""),
		APM: &ProxyAPM{DataCollectionStatus: new(ProxyAPMDataCollectionEnabled),
			AdditionalResourceAttributes: []ProxyAPMResourceAttribute{{Key: "a", SignalType: ProxyAPMSignalLogs}}}}}
	if !reflect.DeepEqual(proxies, wantProxies) {
		t.Errorf("ProxyGet() = %+v, want %+v", proxies, wantProxies)
	}
	history, err := client.HistoryGet(t.Context(), HistoryGetParams{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []History{{Value: "x", Severity: LogSeverityFailureAudit}, {Value: "y"}}; !reflect.DeepEqual(history, want) {
		t.Errorf("HistoryGet() = %+v, want %+v", history, want)
	}
	templates, err := client.TemplateGet(t.Context(), TemplateGetParams{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []Template{{VendorName: new(""), InheritedTags: []InheritedTag{{Tag: "a", Value: "b", Object: InheritedTagObjectHost, ObjectID: "5"}}}}; !reflect.DeepEqual(templates, want) {
		t.Errorf("TemplateGet() = %+v, want %+v", templates, want)
	}
}
