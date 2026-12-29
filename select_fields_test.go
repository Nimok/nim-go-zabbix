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
	// The server returns a relation under the name of its parameter, apart from these. The decoder ignores
	// case but not underscores, and so does the comparison.
	otherNames := map[string]string{
		"selectEventNames":      "event_names",
		"selectSuppressionData": "suppression_data",
	}

	selects := 0
	client := reflect.TypeFor[Client]()
	for i := range client.NumMethod() {
		method := client.Method(i)
		if !strings.HasSuffix(method.Name, "Get") {
			continue
		}
		params, result := method.Type.In(1), method.Type.Out(0).Elem()
		fields := jsonNames(result)
		for _, name := range jsonNames(params) {
			relation, ok := strings.CutPrefix(name, "select")
			if !ok {
				continue
			}
			selects++
			if other, ok := otherNames[name]; ok {
				relation = other
			}
			if !slices.ContainsFunc(fields, func(field string) bool { return strings.EqualFold(field, relation) }) {
				t.Errorf("%s has %s, but %s has no field for its result", params.Name(), name, result.Name())
			}
		}
	}
	if selects == 0 {
		t.Error("found no select parameters")
	}
}
