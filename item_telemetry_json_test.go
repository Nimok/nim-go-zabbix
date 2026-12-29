package zabbix_test

import (
	"encoding/json"
	"reflect"
	"testing"

	zabbix "github.com/nimok/nim-go-zabbix"
)

func TestItemTelemetryQueryMarshalsNilArraysAsEmpty(t *testing.T) {
	b, err := json.Marshal(zabbix.Item{Query: &zabbix.ItemTelemetryQuery{
		SignalType:        zabbix.ItemTelemetrySignalTraces,
		AggregatedColumns: []zabbix.ItemTelemetryAggregatedColumn{{Function: zabbix.ItemTelemetryFunctionCount, Alias: "n"}},
	}})
	if err != nil {
		t.Fatal(err)
	}

	var got struct {
		Query map[string]any `json:"query"`
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"signal_type":        float64(0),
		"metric_point_type":  float64(0),
		"columns":            []any{},
		"aggregated_columns": []any{map[string]any{"function": float64(4), "alias": "n"}},
		"filter":             map[string]any{"evaltype": float64(0), "conditions": []any{}},
	}
	if !reflect.DeepEqual(got.Query, want) {
		t.Fatalf("query JSON = %s\nwant %v", b, want)
	}
}
