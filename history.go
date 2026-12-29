package zabbix

import (
	"context"
	"encoding/json"
)

// History represents one value returned by history.get.
//
// The fields returned depend on the requested history type: all types return ItemID, Clock, Ns
// and Value, log history (ItemValueTypeLog) also returns ID, Timestamp, Source, Severity and
// LogEventID. Binary history values are base64 encoded. JSON history (ItemValueTypeJSON, Zabbix
// 8.0+) returns the document as a string, re-serialised by the server, so compare it as JSON
// rather than byte for byte.
type History struct {
	ItemID string `json:"itemid,omitempty"`
	Clock  string `json:"clock,omitempty"` // unix ts
	Ns     string `json:"ns,omitempty"`
	Value  string `json:"value,omitempty"`

	// Log history only
	ID         string      `json:"id,omitempty"`
	Timestamp  string      `json:"timestamp,omitempty"` // log entry time, unix ts
	Source     string      `json:"source,omitempty"`
	Severity   LogSeverity `json:"severity,omitempty"` // e.g. LogSeverityError
	LogEventID string      `json:"logeventid,omitempty"`
}

// LogSeverity is the severity of a log entry (`severity`), as the Windows event log has it. It is
// LogSeverityDefault for an entry without one, and for history of other value types. It is not the
// Severity of a trigger, and the values are not in order of severity.
type LogSeverity int

const (
	LogSeverityDefault      LogSeverity = 0 // none given
	LogSeverityInformation  LogSeverity = 1
	LogSeverityWarning      LogSeverity = 2
	LogSeverityError        LogSeverity = 4
	LogSeverityFailureAudit LogSeverity = 7
	LogSeveritySuccessAudit LogSeverity = 8
	LogSeverityCritical     LogSeverity = 9
	LogSeverityVerbose      LogSeverity = 10
)

type HistoryGetParams struct {
	GetParams

	History *ItemValueType `json:"history,omitempty"` // value type to return; Zabbix default is ItemValueTypeUnsigned
	HostIDs []string       `json:"hostids,omitempty"`
	ItemIDs []string       `json:"itemids,omitempty"`

	TimeFrom *int64 `json:"time_from,omitempty"` // Unix timestamp (seconds)
	TimeTill *int64 `json:"time_till,omitempty"` // Unix timestamp (seconds)

	// MaxValueSize caps the bytes returned per value; nil leaves the server default. Zabbix 8.0
	// truncates binary and JSON history values to 64 KiB by default; set
	// new(HistoryValueSizeUnlimited) for whole values. Truncation is by bytes, so a truncated
	// JSON value is no longer valid JSON. Only Zabbix 8.0+ accepts it, and only
	// for binary and JSON history (History 5 or 6): elsewhere HistoryGet leaves it out, because
	// the server would reject the request and does not truncate those values anyway.
	MaxValueSize *HistoryValueSize `json:"maxValueSize,omitempty"`
}

// HistoryValueSize is the history.get maxValueSize in bytes, 1 to 134217728 (128 MiB).
type HistoryValueSize int

// HistoryValueSizeUnlimited returns values whole; it is sent as null.
const HistoryValueSizeUnlimited HistoryValueSize = 0

func (s HistoryValueSize) MarshalJSON() ([]byte, error) {
	if s == HistoryValueSizeUnlimited {
		return []byte("null"), nil
	}
	return json.Marshal(int(s))
}

// HistoryClearParams is a list of item IDs whose history should be cleared.
type HistoryClearParams []string

type HistoryClearResponse struct {
	ItemIDs []string `json:"itemids"`
}

// HistoryPushValue is a single value sent with history.push. Identify the item either by
// ItemID or by Host and Key. Only trapper and HTTP agent items with AllowTraps accept pushed values.
type HistoryPushValue struct {
	ItemID string `json:"itemid,omitempty"`
	Host   string `json:"host,omitempty"`  // technical host name; used together with Key
	Key    string `json:"key,omitempty"`   // item key; used together with Host
	Value  string `json:"value"`           // required
	Clock  int64  `json:"clock,omitempty"` // unix ts; defaults to the current time
	Ns     int    `json:"ns,omitempty"`
}

type HistoryPushParams []HistoryPushValue

// HistoryPushResult is the per-value result of history.push, in the same order as the pushed values.
type HistoryPushResult struct {
	ItemID string `json:"itemid,omitempty"`
	Error  string `json:"error,omitempty"` // set if the value was rejected
}

type HistoryPushResponse struct {
	Response string              `json:"response"` // "success"
	Data     []HistoryPushResult `json:"data"`
}

func (z *zabbixClient) HistoryGet(ctx context.Context, params HistoryGetParams) ([]History, error) {

	var result []History

	if params.MaxValueSize != nil && !z.acceptsMaxValueSize(params.History) {
		params.MaxValueSize = nil
	}

	err := z.makeRequest(ctx, "history.get", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// HistoryCount returns the number of history values HistoryGet would return for params
// (history.get with countOutput).
func (z *zabbixClient) HistoryCount(ctx context.Context, params HistoryGetParams) (int, error) {
	params.MaxValueSize = nil // limits value size only; history.get rejects it for most history types
	return z.count(ctx, "history.get", params)
}

// acceptsMaxValueSize reports whether history.get takes maxValueSize for this history type.
// An unknown server version gets the benefit of the doubt.
func (z *zabbixClient) acceptsMaxValueSize(history *ItemValueType) bool {
	if history == nil || (*history != ItemValueTypeBinary && *history != ItemValueTypeJSON) {
		return false
	}
	v := z.ServerVersion()
	return v.IsZero() || v.AtLeast(8, 0)
}

func (z *zabbixClient) HistoryClear(ctx context.Context, params HistoryClearParams) (*HistoryClearResponse, error) {

	var result HistoryClearResponse

	err := z.makeRequest(ctx, "history.clear", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (z *zabbixClient) HistoryPush(ctx context.Context, params HistoryPushParams) (*HistoryPushResponse, error) {

	var result HistoryPushResponse

	err := z.makeRequest(ctx, "history.push", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
