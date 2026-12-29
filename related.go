package zabbix

// The types below are returned by the select parameters of other objects, e.g. SelectTriggers. They
// hold the main properties; the server's other ones are not decoded.

// Trigger is a trigger related to a host, template or item.
type Trigger struct {
	TriggerID   string        `json:"triggerid"`
	Description string        `json:"description"` // name of the trigger
	Expression  string        `json:"expression"`  // with function IDs, e.g. "{13152}>5"
	Priority    Severity      `json:"priority"`    // e.g. SeverityHigh
	Status      TriggerStatus `json:"status"`      // TriggerStatusEnabled or TriggerStatusDisabled
	Value       TriggerValue  `json:"value"`       // TriggerValueOK or TriggerValueProblem
}

// TriggerStatus is whether a trigger is enabled (`status`).
type TriggerStatus int

const (
	TriggerStatusEnabled  TriggerStatus = 0
	TriggerStatusDisabled TriggerStatus = 1
)

// TriggerValue is whether a trigger is in a problem state (`value`).
type TriggerValue int

const (
	TriggerValueOK      TriggerValue = 0
	TriggerValueProblem TriggerValue = 1
)

// Graph is a graph related to a host or template.
type Graph struct {
	GraphID string `json:"graphid"`
	Name    string `json:"name"`
}

// HTTPTest is a web scenario related to a host or template.
type HTTPTest struct {
	HTTPTestID string         `json:"httptestid"`
	HostID     string         `json:"hostid"`
	Name       string         `json:"name"`
	Delay      string         `json:"delay"`  // execution interval, e.g. "1m"
	Status     HTTPTestStatus `json:"status"` // HTTPTestStatusEnabled or HTTPTestStatusDisabled
}

// HTTPTestStatus is whether a web scenario is enabled (`status`).
type HTTPTestStatus int

const (
	HTTPTestStatusEnabled  HTTPTestStatus = 0
	HTTPTestStatusDisabled HTTPTestStatus = 1
)
