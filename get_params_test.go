package zabbix

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestGetParamsKeepSharedSelections(t *testing.T) {
	shared := GetParameters{
		Sortfield:      []string{"name"},
		Sortorder:      GetParametersSortOrderDESC,
		Limit:          4,
		SelectHosts:    []string{"host"},
		SelectItems:    SelectCount,
		SelectTriggers: []string{"triggerid"},
	}
	for _, tc := range []struct {
		name   string
		params any
		want   map[string]string
	}{
		{"hostgroup", HostGroupGetParameters{GetParameters: shared},
			map[string]string{"sortfield": `["name"]`, "selectHosts": `["host"]`}},
		{"proxy", ProxyGetParameters{GetParameters: shared},
			map[string]string{"sortfield": `["name"]`, "selectHosts": `["host"]`}},
		{"template", TemplateGetParameters{GetParameters: shared},
			map[string]string{"sortfield": `["name"]`, "selectHosts": `["host"]`,
				"selectItems": `"count"`, "selectTriggers": `["triggerid"]`}},
		{"maintenance", MaintenanceGetParams{GetParameters: shared},
			map[string]string{"sortfield": `["name"]`, "selectHosts": `["host"]`,
				"selectTriggers": `["triggerid"]`}},
		{"explicit override", HostGroupGetParameters{GetParameters: shared, SortField: "groupid", SelectHosts: SelectCount},
			map[string]string{"sortfield": `"groupid"`, "selectHosts": `"count"`}},
		{"unset", HostGroupGetParameters{},
			map[string]string{"sortfield": "", "selectHosts": "", "sortorder": "", "limit": ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.params)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(raw, &fields); err != nil {
				t.Fatal(err)
			}
			for key, want := range tc.want {
				if got := string(fields[key]); got != want {
					t.Errorf("%s = %s, want %s\nJSON: %s", key, got, want, raw)
				}
			}
		})
	}
}

// getParamTypes are the parameter types of every Get method.
var getParamTypes = []any{
	HistoryGetParams{},
	HostGetParameters{},
	HostGroupGetParameters{},
	HostInterfaceGetParams{},
	ItemGetParams{},
	MaintenanceGetParams{},
	ProblemGetParams{},
	ProxyGetParameters{},
	TemplateGetParameters{},
	TrendGetParams{},
}

// jsonNames returns the JSON names t marshals, including those of embedded structs.
func jsonNames(t reflect.Type) []string {
	var names []string
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			names = append(names, jsonNames(f.Type)...)
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name != "" && name != "-" {
			names = append(names, name)
		}
	}
	return names
}

// TestGetParamsOmitShapeChangingOptions checks that no Get method can send a parameter
// that changes the result away from the list it decodes into.
func TestGetParamsOmitShapeChangingOptions(t *testing.T) {
	banned := map[string]string{
		"preservekeys": "returns an object keyed by ID instead of a list",
		"countOutput":  "returns a count instead of a list; use the Count method",
	}
	for _, p := range getParamTypes {
		typ := reflect.TypeOf(p)
		for _, name := range jsonNames(typ) {
			if why, ok := banned[name]; ok {
				t.Errorf("%s sends %q, which %s", typ.Name(), name, why)
			}
		}
	}
}
