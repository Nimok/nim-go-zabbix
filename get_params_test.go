package zabbix

import (
	"reflect"
	"strings"
	"testing"
)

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
