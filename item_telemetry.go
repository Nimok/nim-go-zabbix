package zabbix

import "encoding/json"

// ItemTelemetryQuery is the query of a telemetry query item (ItemTypeTelemetryQuery, Zabbix 8.0+):
// what the item reads from the telemetry data, how it filters the records and how it aggregates
// them into the item value.
//
// Zabbix requires the whole object on create and update, including the arrays when they are
// empty; nil Columns and Filter.Conditions are sent as empty arrays.
type ItemTelemetryQuery struct {
	SignalType        ItemTelemetrySignalType         `json:"signal_type"`        // e.g. ItemTelemetrySignalMetrics
	MetricPointType   ItemTelemetryMetricPointType    `json:"metric_point_type"`  // used for ItemTelemetrySignalMetrics
	Columns           []ItemTelemetryColumn           `json:"columns"`            // may be empty
	AggregatedColumns []ItemTelemetryAggregatedColumn `json:"aggregated_columns"` // at least one
	Filter            ItemTelemetryFilter             `json:"filter"`
}

// ItemTelemetryColumn is a telemetry data column the query reads, e.g. "MetricName", or
// "Attributes" with AttributeKey for a column that holds key-value pairs.
type ItemTelemetryColumn struct {
	Column       string `json:"column"`
	AttributeKey string `json:"attribute_key,omitempty"` // required for key-value columns
}

// ItemTelemetryAggregatedColumn calculates one named value of the item from the column records.
type ItemTelemetryAggregatedColumn struct {
	Column     string                `json:"column,omitempty"`     // not used with ItemTelemetryFunctionCount
	Function   ItemTelemetryFunction `json:"function"`             // e.g. ItemTelemetryFunctionAvg
	Parameters []string              `json:"parameters,omitempty"` // ItemTelemetryFunctionPercentile: the percentile, e.g. []string{"95"}
	Alias      string                `json:"alias"`                // unique name of the value; not "clock"
}

// ItemTelemetryFilter selects the column records the query uses.
type ItemTelemetryFilter struct {
	EvalType    ItemTelemetryFilterEvalType    `json:"evaltype"`               // e.g. ItemTelemetryFilterEvalAnd
	Conditions  []ItemTelemetryFilterCondition `json:"conditions"`             // may be empty
	Formula     string                         `json:"formula,omitempty"`      // required for ItemTelemetryFilterEvalCustom
	EvalFormula string                         `json:"eval_formula,omitempty"` // read-only
}

// ItemTelemetryFilterCondition is one condition of an ItemTelemetryFilter.
type ItemTelemetryFilterCondition struct {
	Column       string                      `json:"column"`
	AttributeKey string                      `json:"attribute_key,omitempty"` // required for key-value columns
	Operator     ItemTelemetryFilterOperator `json:"operator"`                // e.g. ItemTelemetryFilterOperatorEquals
	Value        string                      `json:"value,omitempty"`         // not used with ItemTelemetryFilterOperatorExists
	FormulaID    string                      `json:"formulaid,omitempty"`     // e.g. "A"; required for ItemTelemetryFilterEvalCustom
}

// MarshalJSON sends nil Columns and Filter.Conditions as [], which Zabbix requires.
func (q ItemTelemetryQuery) MarshalJSON() ([]byte, error) {
	type plain ItemTelemetryQuery
	if q.Columns == nil {
		q.Columns = []ItemTelemetryColumn{}
	}
	if q.Filter.Conditions == nil {
		q.Filter.Conditions = []ItemTelemetryFilterCondition{}
	}
	return json.Marshal(plain(q))
}

// ItemTelemetrySignalType is the telemetry signal a query reads (`signal_type`).
type ItemTelemetrySignalType int

const (
	ItemTelemetrySignalTraces  ItemTelemetrySignalType = 0
	ItemTelemetrySignalMetrics ItemTelemetrySignalType = 1
	ItemTelemetrySignalLogs    ItemTelemetrySignalType = 2
)

// ItemTelemetryMetricPointType is the metric point type a metrics query reads (`metric_point_type`).
type ItemTelemetryMetricPointType int

const (
	ItemTelemetryMetricPointSum                  ItemTelemetryMetricPointType = 0
	ItemTelemetryMetricPointGauge                ItemTelemetryMetricPointType = 1
	ItemTelemetryMetricPointHistogram            ItemTelemetryMetricPointType = 2
	ItemTelemetryMetricPointExponentialHistogram ItemTelemetryMetricPointType = 3
)

// ItemTelemetryFunction is how an aggregated column calculates its value (`function`).
type ItemTelemetryFunction int

const (
	ItemTelemetryFunctionMin        ItemTelemetryFunction = 1
	ItemTelemetryFunctionMax        ItemTelemetryFunction = 2
	ItemTelemetryFunctionAvg        ItemTelemetryFunction = 3
	ItemTelemetryFunctionCount      ItemTelemetryFunction = 4
	ItemTelemetryFunctionSum        ItemTelemetryFunction = 5
	ItemTelemetryFunctionPercentile ItemTelemetryFunction = 8
)

// ItemTelemetryFilterEvalType is how the conditions of a filter combine (`evaltype`).
type ItemTelemetryFilterEvalType int

const (
	ItemTelemetryFilterEvalAndOr  ItemTelemetryFilterEvalType = 0
	ItemTelemetryFilterEvalAnd    ItemTelemetryFilterEvalType = 1
	ItemTelemetryFilterEvalOr     ItemTelemetryFilterEvalType = 2
	ItemTelemetryFilterEvalCustom ItemTelemetryFilterEvalType = 3 // set ItemTelemetryFilter.Formula
)

// ItemTelemetryFilterOperator compares a column with a condition value (`operator`).
type ItemTelemetryFilterOperator int

const (
	ItemTelemetryFilterOperatorEquals         ItemTelemetryFilterOperator = 0
	ItemTelemetryFilterOperatorNotEquals      ItemTelemetryFilterOperator = 1
	ItemTelemetryFilterOperatorContains       ItemTelemetryFilterOperator = 2  // text columns
	ItemTelemetryFilterOperatorNotContains    ItemTelemetryFilterOperator = 3  // text columns
	ItemTelemetryFilterOperatorGreaterOrEqual ItemTelemetryFilterOperator = 5  // numeric columns
	ItemTelemetryFilterOperatorLessOrEqual    ItemTelemetryFilterOperator = 6  // numeric columns
	ItemTelemetryFilterOperatorExists         ItemTelemetryFilterOperator = 12 // key-value columns
)
