package zabbix

// The types below are returned by the select parameters of other objects, e.g. SelectTriggers. They
// hold the main properties; the server's other ones are not decoded.

// Trigger is a trigger related to a host, template or item.
type Trigger struct {
	TriggerID   string         `json:"triggerid,omitempty"`
	Description string         `json:"description,omitempty"` // name of the trigger
	Expression  string         `json:"expression,omitempty"`  // with function IDs, e.g. "{13152}>5"
	Priority    *Severity      `json:"priority,omitempty"`    // e.g. SeverityHigh
	Status      *TriggerStatus `json:"status,omitempty"`      // TriggerStatusEnabled or TriggerStatusDisabled
	Value       TriggerValue   `json:"value,omitempty"`       // TriggerValueOK or TriggerValueProblem (read-only)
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
	GraphID string `json:"graphid,omitempty"`
	Name    string `json:"name,omitempty"`
}

// HTTPTest is a web scenario related to a host or template.
type HTTPTest struct {
	HTTPTestID string          `json:"httptestid,omitempty"`
	HostID     string          `json:"hostid,omitempty"`
	Name       string          `json:"name,omitempty"`
	Delay      string          `json:"delay,omitempty"`  // execution interval, e.g. "1m"
	Status     *HTTPTestStatus `json:"status,omitempty"` // HTTPTestStatusEnabled or HTTPTestStatusDisabled
}

// HTTPTestStatus is whether a web scenario is enabled (`status`).
type HTTPTestStatus int

const (
	HTTPTestStatusEnabled  HTTPTestStatus = 0
	HTTPTestStatusDisabled HTTPTestStatus = 1
)
