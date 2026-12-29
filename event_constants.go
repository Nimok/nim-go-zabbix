package zabbix

// Severity is the severity of a trigger, event or problem (`severity`, `priority`).
// Severities can be compared, e.g. p.Severity >= SeverityHigh.
type Severity int

const (
	SeverityNotClassified Severity = 0
	SeverityInformation   Severity = 1
	SeverityWarning       Severity = 2
	SeverityAverage       Severity = 3
	SeverityHigh          Severity = 4
	SeverityDisaster      Severity = 5
)

// EventSource is what created an event or problem (`source`).
type EventSource int

const (
	EventSourceTrigger  EventSource = 0
	EventSourceInternal EventSource = 3 // e.g. an item that became not supported
	EventSourceService  EventSource = 4 // a service status update
)

// EventObject is the type of object an event or problem is about (`object`).
type EventObject int

const (
	EventObjectTrigger EventObject = 0 // EventSourceTrigger or EventSourceInternal
	EventObjectItem    EventObject = 4 // EventSourceInternal
	EventObjectLLDRule EventObject = 5 // EventSourceInternal
	EventObjectService EventObject = 6 // EventSourceService
)

// EventUpdateAction is a bitmask of the changes made by an event or problem update (`action`).
// Check for one with &, e.g. a.Action&EventUpdateClose != 0.
type EventUpdateAction int

const (
	EventUpdateClose                 EventUpdateAction = 1
	EventUpdateAcknowledge           EventUpdateAction = 2
	EventUpdateMessage               EventUpdateAction = 4
	EventUpdateSeverity              EventUpdateAction = 8
	EventUpdateUnacknowledge         EventUpdateAction = 16
	EventUpdateSuppress              EventUpdateAction = 32
	EventUpdateUnsuppress            EventUpdateAction = 64
	EventUpdateRankToCause           EventUpdateAction = 128
	EventUpdateRankToSymptom         EventUpdateAction = 256
	EventUpdateMaintenanceSuppress   EventUpdateAction = 512  // Zabbix 8.0+
	EventUpdateMaintenanceUnsuppress EventUpdateAction = 1024 // Zabbix 8.0+
	EventUpdateCEP                   EventUpdateAction = 2048 // Zabbix 8.0+; made by a CEP rule. ProblemGetParams.Action can't combine it with the maintenance ones
)
