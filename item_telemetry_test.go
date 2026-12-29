package zabbix_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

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

func TestCreateTelemetryQueryItem(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("Initial auth failed:", err)
	}
	if v := client.ServerVersion(); !v.AtLeast(8, 0) {
		t.Skipf("telemetry query items need Zabbix 8.0+, server is %s", v)
	}

	query := zabbix.ItemTelemetryQuery{
		SignalType:      zabbix.ItemTelemetrySignalMetrics,
		MetricPointType: zabbix.ItemTelemetryMetricPointGauge,
		Columns: []zabbix.ItemTelemetryColumn{
			{Column: "MetricName"},
			{Column: "Attributes", AttributeKey: "route"},
		},
		AggregatedColumns: []zabbix.ItemTelemetryAggregatedColumn{
			{Column: "Value", Function: zabbix.ItemTelemetryFunctionAvg, Alias: "avg"},
			{Function: zabbix.ItemTelemetryFunctionCount, Alias: "n"},
			{Column: "Value", Function: zabbix.ItemTelemetryFunctionPercentile, Parameters: []string{"95"}, Alias: "p95"},
		},
		Filter: zabbix.ItemTelemetryFilter{
			EvalType: zabbix.ItemTelemetryFilterEvalAndOr,
			Conditions: []zabbix.ItemTelemetryFilterCondition{
				{Column: "MetricName", Operator: zabbix.ItemTelemetryFilterOperatorEquals, Value: "http.server.requests"},
				{Column: "Attributes", AttributeKey: "route", Operator: zabbix.ItemTelemetryFilterOperatorExists},
			},
		},
	}

	suffix := time.Now().Format("20060102150405.000000")
	resp, err := client.ItemCreate(ctx, zabbix.ItemCreateParams{Item: zabbix.Item{
		HostID:        "10084",
		Name:          "Test telemetry query " + suffix,
		Key:           "test.telemetry[" + suffix + "]",
		Type:          new(zabbix.ItemTypeTelemetryQuery),
		ValueType:     new(zabbix.ItemValueTypeText),
		Delay:         "1m",
		Query:         &query,
		TimeShift:     "30s",
		LookbackLimit: "1h",
		Granularity:   "1m",
	}})
	if err != nil {
		t.Fatal("Item create failed:", err)
	}
	if len(resp.ItemIDs) != 1 {
		t.Fatalf("ItemCreate returned %v, want one ID", resp.ItemIDs)
	}
	itemID := resp.ItemIDs[0]
	t.Cleanup(func() {
		if _, err := client.ItemDelete(ctx, zabbix.ItemDeleteParams{itemID}); err != nil {
			t.Log("Item cleanup failed:", err)
		}
	})

	item := getItem(t, ctx, client, itemID)
	if item.Type == nil || *item.Type != zabbix.ItemTypeTelemetryQuery {
		t.Fatalf("Type = %v, want %d", item.Type, zabbix.ItemTypeTelemetryQuery)
	}
	if item.TimeShift != "30s" || item.LookbackLimit != "1h" || item.Granularity != "1m" {
		t.Fatalf("time_shift/lookback_limit/granularity = %q/%q/%q, want 30s/1h/1m",
			item.TimeShift, item.LookbackLimit, item.Granularity)
	}
	if item.Query == nil {
		t.Fatal("Query not returned")
	}
	got := *item.Query
	if got.SignalType != query.SignalType || got.MetricPointType != query.MetricPointType {
		t.Fatalf("signal_type/metric_point_type = %d/%d, want %d/%d",
			got.SignalType, got.MetricPointType, query.SignalType, query.MetricPointType)
	}
	if !reflect.DeepEqual(got.Columns, query.Columns) {
		t.Fatalf("Columns = %+v, want %+v", got.Columns, query.Columns)
	}
	if len(got.AggregatedColumns) != len(query.AggregatedColumns) {
		t.Fatalf("AggregatedColumns = %+v, want %+v", got.AggregatedColumns, query.AggregatedColumns)
	}
	for i, ac := range got.AggregatedColumns {
		w := query.AggregatedColumns[i]
		if ac.Column != w.Column || ac.Function != w.Function || ac.Alias != w.Alias ||
			len(ac.Parameters) != len(w.Parameters) || (len(w.Parameters) > 0 && ac.Parameters[0] != w.Parameters[0]) {
			t.Fatalf("AggregatedColumns[%d] = %+v, want %+v", i, ac, w)
		}
	}
	// Zabbix may reorder the conditions and generates their formulaid and the eval_formula.
	if got.Filter.EvalType != query.Filter.EvalType || got.Filter.EvalFormula == "" {
		t.Fatalf("Filter = %+v, want evaltype %d and a generated eval_formula", got.Filter, query.Filter.EvalType)
	}
	if len(got.Filter.Conditions) != len(query.Filter.Conditions) {
		t.Fatalf("Filter.Conditions = %+v, want %+v", got.Filter.Conditions, query.Filter.Conditions)
	}
	for _, w := range query.Filter.Conditions {
		found := false
		for _, c := range got.Filter.Conditions {
			c.FormulaID = ""
			if c == w {
				found = true
			}
		}
		if !found {
			t.Fatalf("Filter.Conditions = %+v, missing %+v", got.Filter.Conditions, w)
		}
	}

	// Columns and Conditions left nil must still be accepted (sent as []).
	if _, err := client.ItemUpdate(ctx, zabbix.ItemUpdateParams{Item: zabbix.Item{
		ItemID: itemID,
		Query: &zabbix.ItemTelemetryQuery{
			SignalType:        zabbix.ItemTelemetrySignalLogs,
			AggregatedColumns: []zabbix.ItemTelemetryAggregatedColumn{{Function: zabbix.ItemTelemetryFunctionCount, Alias: "n"}},
		},
	}}); err != nil {
		t.Fatal("Item update failed:", err)
	}
	item = getItem(t, ctx, client, itemID)
	if item.Query == nil || item.Query.SignalType != zabbix.ItemTelemetrySignalLogs ||
		len(item.Query.Columns) != 0 || len(item.Query.Filter.Conditions) != 0 {
		t.Fatalf("Query after update = %+v, want logs query without columns or conditions", item.Query)
	}

	// Other item types return "query": [], which must decode to nil.
	trapperID := createTestItem(t, ctx, client, "Test telemetry query trapper")
	t.Cleanup(func() {
		if _, err := client.ItemDelete(ctx, zabbix.ItemDeleteParams{trapperID}); err != nil {
			t.Log("Item cleanup failed:", err)
		}
	})
	if trapper := getItem(t, ctx, client, trapperID); trapper.Query != nil {
		t.Fatalf("trapper item Query = %+v, want nil", trapper.Query)
	}
}

func getItem(t *testing.T, ctx context.Context, client zabbix.Client, itemID string) zabbix.Item {
	t.Helper()
	items, err := client.ItemGet(ctx, zabbix.ItemGetParams{
		GetParameters: zabbix.GetParameters{Output: "extend"},
		ItemIDs:       []string{itemID},
	})
	if err != nil {
		t.Fatal("Item get failed:", err)
	}
	if len(items) != 1 {
		t.Fatalf("ItemGet returned %d items, want 1", len(items))
	}
	return items[0]
}
