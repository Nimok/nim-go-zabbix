package zabbix

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestSelectsHaveResultFields checks that every select parameter of every Get method has a field that
// receives its result. The decoder drops data without a field, without an error.
func TestSelectsHaveResultFields(t *testing.T) {
	// The server returns the discovery data of a host or item under the names of the parameters, but
	// problem.get has snake case names, so the comparison ignores case and underscores.
	normalize := func(name string) string { return strings.ToLower(strings.ReplaceAll(name, "_", "")) }

	selects := 0
	client := reflect.TypeFor[Client]()
	for i := range client.NumMethod() {
		method := client.Method(i)
		if !strings.HasSuffix(method.Name, "Get") {
			continue
		}
		params, result := method.Type.In(1), method.Type.Out(0).Elem()
		var fields []string
		for _, name := range jsonNames(result) {
			fields = append(fields, normalize(name))
		}
		for _, name := range jsonNames(params) {
			relation, ok := strings.CutPrefix(name, "select")
			if !ok {
				continue
			}
			selects++
			if !slices.Contains(fields, normalize(relation)) {
				t.Errorf("%s has %s, but %s has no field for its result", params.Name(), name, result.Name())
			}
		}
	}
	if selects == 0 {
		t.Error("found no select parameters")
	}
}
