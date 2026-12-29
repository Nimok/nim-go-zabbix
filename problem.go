package zabbix

import "context"

type ProblemGetParams struct {
	GetParams

	EventIDs      []string `json:"eventids,omitempty"`
	GroupIDs      []string `json:"groupids,omitempty"`
	HostIDs       []string `json:"hostids,omitempty"`
	ObjectIDs     []string `json:"objectids,omitempty"`
	ActionUserIDs []string `json:"action_userids,omitempty"`

	// Basic filters
	Source       *EventSource      `json:"source,omitempty"`       // default EventSourceTrigger
	Object       *EventObject      `json:"object,omitempty"`       // default EventObjectTrigger
	Acknowledged *bool             `json:"acknowledged,omitempty"` // true=only acked, false=only unacked
	Action       EventUpdateAction `json:"action,omitempty"`       // only problems where one update did all of these; bitmask, e.g. EventUpdateAcknowledge | EventUpdateMessage
	Suppressed   *bool             `json:"suppressed,omitempty"`   // true=only suppressed
	Symptom      *bool             `json:"symptom,omitempty"`      // true=symptom, false=cause
	Severities   []Severity        `json:"severities,omitempty"`   // applies to EventObjectTrigger and EventObjectService

	// Tag search rules and tags
	EvalType *TagEvalType `json:"evaltype,omitempty"` // TagEvalTypeAndOr (default) or TagEvalTypeOr
	Tags     []TagFilter  `json:"tags,omitempty"`

	// Time / range filters
	Recent      *bool  `json:"recent,omitempty"`       // include recently RESOLVED
	EventIDFrom string `json:"eventid_from,omitempty"` // >= given ID
	EventIDTill string `json:"eventid_till,omitempty"` // <= given ID
	TimeFrom    *int64 `json:"time_from,omitempty"`    // Unix timestamp (seconds)
	TimeTill    *int64 `json:"time_till,omitempty"`    // Unix timestamp (seconds)

	// Select/expand related data
	SelectAcknowledges    any `json:"selectAcknowledges,omitempty"`    // e.g. "extend", SelectCount or []string
	SelectTags            any `json:"selectTags,omitempty"`            // e.g. "extend" or []string
	SelectSuppressionData any `json:"selectSuppressionData,omitempty"` // e.g. "extend" or []string

}

// Problem represents one entry returned by problem.get.
//
// A field left out of Output has its zero value, e.g. SeverityNotClassified or false.
type Problem struct {
	// Core problem fields
	EventID       string      `json:"eventid"`       // ID
	Source        EventSource `json:"source"`        // e.g. EventSourceTrigger
	Object        EventObject `json:"object"`        // e.g. EventObjectTrigger; depends on Source
	ObjectID      string      `json:"objectid"`      // related object ID
	Clock         int64       `json:"clock"`         // when the problem started, unix ts
	Ns            int         `json:"ns"`            // nanoseconds after Clock
	REventID      string      `json:"r_eventid"`     // recovery event ID
	RClock        int64       `json:"r_clock"`       // when the problem was resolved, unix ts; 0 if it is not
	RNs           int         `json:"r_ns"`          // nanoseconds after RClock
	CauseEventID  string      `json:"cause_eventid"` // ID of the cause event
	CorrelationID string      `json:"correlationid"` // correlation rule ID (if recovered by rule)
	UserID        string      `json:"userid"`        // user who manually closed the problem (if any)
	Name          string      `json:"name"`          // resolved problem name (may be empty for unresolved)
	Acknowledged  bool        `json:"acknowledged"`
	Severity      Severity    `json:"severity"` // e.g. SeverityHigh
	Suppressed    bool        `json:"suppressed"`
	OpData        string      `json:"opdata"` // operational data with expanded macros

	// Added when requested:
	URLs            []ProblemMediaURL       `json:"urls,omitempty"`             // media-type URLs (active only)
	Acknowledges    []ProblemAcknowledge    `json:"acknowledges,omitempty"`     // selectAcknowledges
	Tags            []Tag                   `json:"tags,omitempty"`             // selectTags
	SuppressionData []ProblemSuppressionRef `json:"suppression_data,omitempty"` // selectSuppressionData

	// AcknowledgesCount is the number of updates, filled when SelectAcknowledges is SelectCount ("count").
	AcknowledgesCount int `json:"-" count:"acknowledges"`
}

// ProblemMediaURL corresponds to entries in Problem.URLs.
type ProblemMediaURL struct {
	Name string `json:"name"` // defined URL name
	URL  string `json:"url"`  // actual URL
}

// ProblemAcknowledge is returned when selectAcknowledges is used.
type ProblemAcknowledge struct {
	AcknowledgeID string            `json:"acknowledgeid"`  // ID
	UserID        string            `json:"userid"`         // who updated
	EventID       string            `json:"eventid"`        // event updated
	Clock         int64             `json:"clock"`          // when, unix ts
	Message       string            `json:"message"`        // update message
	Action        EventUpdateAction `json:"action"`         // what the update did; bitmask, e.g. EventUpdateAcknowledge | EventUpdateMessage
	OldSeverity   Severity          `json:"old_severity"`   // severity before the update; only set with EventUpdateSeverity
	NewSeverity   Severity          `json:"new_severity"`   // severity after the update; only set with EventUpdateSeverity
	SuppressUntil int64             `json:"suppress_until"` // suppression end time, unix ts
	TaskID        string            `json:"taskid"`         // task id (rank change)
}

// ProblemSuppressionRef is returned when selectSuppressionData is used.
type ProblemSuppressionRef struct {
	MaintenanceID string `json:"maintenanceid"`  // active maintenance ID (if any)
	UserID        string `json:"userid"`         // who suppressed the problem
	SuppressUntil int64  `json:"suppress_until"` // suppression end time, unix ts
}

func (z *zabbixClient) ProblemGet(ctx context.Context, params ProblemGetParams) ([]Problem, error) {

	var result []Problem

	err := z.makeRequest(ctx, "problem.get", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// ProblemCount returns the number of problems ProblemGet would return for params
// (problem.get with countOutput).
func (z *zabbixClient) ProblemCount(ctx context.Context, params ProblemGetParams) (int, error) {
	return z.count(ctx, "problem.get", params)
}
