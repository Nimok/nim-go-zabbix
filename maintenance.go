package zabbix

import (
	"context"
	"slices"
)

// Maintenance represents a Zabbix maintenance period.
//
// In MaintenanceUpdate, a nil field is left unchanged. Fields that can be set to 0 or cleared are
// pointers, e.g. Description: new(""). An empty, non-nil list clears the list, e.g.
// Tags: []MaintenanceProblemTag{}. TimePeriods can't be cleared: the server rejects an empty list.
//
// MaintenanceGet returns empty lists as non-nil. The server rejects Tags, Triggers and EventNames for
// MaintenanceTypeNoData, even when empty. Create and update leave the empty ones out when
// MaintenanceType is set; if you didn't fetch it, set those lists to nil before passing the
// maintenance back. TimePeriods, Tags and EventNames can be passed back if you fetched them with
// SelectExtendedOutput; with fewer fields, the server fills in defaults, e.g. a period without its type
// becomes a one-time one and a tag without its operator matches with Contains.
type Maintenance struct {
	MaintenanceID string `json:"maintenanceid,omitempty"` // read-only; required for update
	Name          string `json:"name,omitempty"`          // required for create

	ActiveSince int64 `json:"active_since,omitempty"` // required for create; unix ts
	ActiveTill  int64 `json:"active_till,omitempty"`  // required for create; unix ts

	Description     *string                  `json:"description,omitempty"`
	MaintenanceType *MaintenanceType         `json:"maintenance_type,omitempty"` // e.g. MaintenanceTypeWithData or MaintenanceTypeNoData
	TagsEvalType    *MaintenanceTagsEvalType `json:"tags_evaltype,omitempty"`    // e.g. MaintenanceTagsEvalTypeAndOr or MaintenanceTagsEvalTypeOr

	HostGroups  []HostGroupRef          `json:"groups,omitzero"`      // required if hosts not set; MaintenanceGet fills it with SelectHostGroups
	Hosts       []HostRef               `json:"hosts,omitzero"`       // required if groups not set
	TimePeriods []MaintenanceTimePeriod `json:"timeperiods,omitzero"` // required for create
	Tags        []MaintenanceProblemTag `json:"tags,omitzero"`        // only for MaintenanceTypeWithData

	// Triggers limits the maintenance to problems of these triggers. Zabbix 8.0+; only for
	// MaintenanceTypeWithData. With Hosts and HostGroups it is one of the targets, at least
	// one of which must be set. maintenance.get fills it when SelectTriggers is set (only the
	// trigger ID is kept). On update, the list replaces the current triggers;
	// an empty list removes them.
	Triggers []TriggerRef `json:"triggers,omitzero"`
	// EventNames limits the maintenance to problems whose event name matches. Zabbix 8.0+;
	// only for MaintenanceTypeWithData. maintenance.get fills it when SelectEventNames is set.
	// On update, the list replaces the current event names; an empty list removes them.
	EventNames []MaintenanceEventName `json:"event_names,omitzero"`

	// ReturnedHostGroups holds the host groups returned by maintenance.get with
	// SelectHostGroups, with their names (read-only). MaintenanceGet also puts their IDs in
	// HostGroups. To change the groups, change HostGroups: create and update ignore this field.
	ReturnedHostGroups []HostGroup `json:"hostgroups,omitempty"`
}

// MaintenanceTimePeriod is when a maintenance is in effect, within its active since and till times. The
// server rejects fields that don't apply to the type, and uses the default for fields that are 0. It
// rounds times down to whole minutes, as it does for the maintenance itself.
type MaintenanceTimePeriod struct {
	Period         int                       `json:"period,omitempty"`          // seconds, at least 300; default MaintenanceDefaultPeriodSeconds
	TimePeriodType MaintenanceTimePeriodType `json:"timeperiod_type,omitempty"` // e.g. MaintenanceTimePeriodWeekly; default MaintenanceTimePeriodOneTime
	StartDate      int64                     `json:"start_date,omitempty"`      // only for one time only; unix ts; default the current time
	StartTime      int                       `json:"start_time,omitempty"`      // seconds since 00:00; daily/weekly/monthly

	// Every is an interval in days for daily periods and in weeks for weekly ones, and the week of the month
	// (MaintenanceWeekFirst to MaintenanceWeekLast) for monthly ones with DayOfWeek. The default is 1.
	Every     int                  `json:"every,omitempty"`
	DayOfWeek MaintenanceDayOfWeek `json:"dayofweek,omitempty"` // e.g. MaintenanceDayMonday | MaintenanceDayFriday; required for weekly
	Day       int                  `json:"day,omitempty"`       // day of the month; monthly needs either Day or DayOfWeek
	Month     MaintenanceMonth     `json:"month,omitempty"`     // e.g. MaintenanceMonthJanuary | MaintenanceMonthJuly; required for monthly
}

// MaintenanceProblemTag represents the Zabbix maintenance "problem tag" object.
type MaintenanceProblemTag struct {
	Tag      string                  `json:"tag"`                // required
	Operator *MaintenanceTagOperator `json:"operator,omitempty"` // e.g. MaintenanceTagOperatorEquals or MaintenanceTagOperatorContains; NotEquals and NotContains need Zabbix 8.0+; nil means the server default (Contains)
	Value    string                  `json:"value,omitempty"`    // tag value
}

// MaintenanceEventName is a maintenance event name condition (Zabbix 8.0+).
type MaintenanceEventName struct {
	Operator MaintenanceEventNameOperator `json:"operator,omitempty"` // MaintenanceEventNameOperatorContains (default) or MaintenanceEventNameOperatorNotContains
	Value    string                       `json:"value"`              // required; the text to match in the event name
}

// HostGroupRef is the minimal object accepted by maintenance.create/update for groups.
type HostGroupRef struct {
	GroupID string `json:"groupid"`
}

// HostRef is the minimal object accepted by maintenance.create/update for hosts.
type HostRef struct {
	HostID string `json:"hostid"`
}

// TriggerRef is the minimal object accepted by maintenance.create/update for triggers.
type TriggerRef struct {
	TriggerID string `json:"triggerid"`
}

// Common API return payload for maintenance.create/update.
type MaintenanceIDsResult struct {
	MaintenanceIDs []string `json:"maintenanceids"`
}

// MaintenanceGetParams are the parameters of MaintenanceGet and MaintenanceCount. The server doesn't
// support SelectCount for the select parameters of maintenances: it returns nothing or an error.
type MaintenanceGetParams struct {
	GetParams

	GroupIDs       []string `json:"groupids,omitempty"`
	HostIDs        []string `json:"hostids,omitempty"`
	MaintenanceIDs []string `json:"maintenanceids,omitempty"`
	TriggerIDs     []string `json:"triggerids,omitempty"` // maintenances that target these triggers; Zabbix 8.0+

	SelectHostGroups  any `json:"selectHostGroups,omitempty"` // result goes to Maintenance.ReturnedHostGroups, and the group IDs to Maintenance.HostGroups
	SelectHosts       any `json:"selectHosts,omitempty"`      // result goes to Maintenance.Hosts, which only keeps the host ID
	SelectTags        any `json:"selectTags,omitempty"`
	SelectTimePeriods any `json:"selectTimeperiods,omitempty"`
	SelectTriggers    any `json:"selectTriggers,omitempty"`   // Zabbix 8.0+; result goes to Maintenance.Triggers
	SelectEventNames  any `json:"selectEventNames,omitempty"` // Zabbix 8.0+; result goes to Maintenance.EventNames
}

type MaintenanceCreateResponse = MaintenanceIDsResult

type MaintenanceUpdateResponse = MaintenanceIDsResult

type MaintenanceDeleteResponse = MaintenanceIDsResult

// hostGroupRefs returns the IDs of groups. It returns nil if groups is nil, or if an ID is missing
// because the select didn't ask for it.
func hostGroupRefs(groups []HostGroup) []HostGroupRef {
	if groups == nil {
		return nil
	}
	refs := make([]HostGroupRef, len(groups))
	for i, g := range groups {
		if g.GroupID == "" {
			return nil
		}
		refs[i].GroupID = g.GroupID
	}
	return refs
}

// MaintenanceGet returns the maintenances that match params.
//
// A maintenance can be passed to MaintenanceUpdate, and to MaintenanceCreate to copy it: clear its
// MaintenanceID and change Name. The copy only has what was fetched, so set SelectHostGroups,
// SelectHosts, SelectTags and SelectTimePeriods, and on Zabbix 8.0+ SelectTriggers and SelectEventNames.
func (z *zabbixClient) MaintenanceGet(ctx context.Context, params MaintenanceGetParams) ([]Maintenance, error) {

	var result []Maintenance

	err := z.makeRequest(ctx, "maintenance.get", params, &result)
	if err != nil {
		return nil, err
	}

	// Zabbix returns the groups as "hostgroups", while create and update take them as "groups".
	for i := range result {
		result[i].HostGroups = hostGroupRefs(result[i].ReturnedHostGroups)
	}

	return result, nil
}

// MaintenanceCount returns the number of maintenances MaintenanceGet would return for params
// (maintenance.get with countOutput).
func (z *zabbixClient) MaintenanceCount(ctx context.Context, params MaintenanceGetParams) (int, error) {
	return z.count(ctx, "maintenance.get", params)
}

// withoutUnusedFilters leaves the empty problem filters out of a maintenance without data collection.
// MaintenanceGet returns them, but the server rejects them for that type, even when empty. Filters
// that are set are still sent, so the server reports them.
func (m Maintenance) withoutUnusedFilters() Maintenance {
	if m.MaintenanceType == nil || *m.MaintenanceType != MaintenanceTypeNoData {
		return m
	}
	if m.TagsEvalType != nil && *m.TagsEvalType == MaintenanceTagsEvalTypeAndOr {
		m.TagsEvalType = nil
	}
	if len(m.Tags) == 0 {
		m.Tags = nil
	}
	if len(m.Triggers) == 0 {
		m.Triggers = nil
	}
	if len(m.EventNames) == 0 {
		m.EventNames = nil
	}
	return m
}

// withoutUnusedEvery leaves Every out of the one-time periods MaintenanceGet returns: it is 1 there, but
// the server rejects every for that type. Those periods always have a StartDate. Without one, the type
// may have been forgotten, e.g. for "every day", so Every is still sent and the server reports it.
func (m Maintenance) withoutUnusedEvery() Maintenance {
	m.TimePeriods = slices.Clone(m.TimePeriods) // the caller's periods stay as they are
	for i := range m.TimePeriods {
		if p := &m.TimePeriods[i]; p.TimePeriodType == MaintenanceTimePeriodOneTime && p.StartDate != 0 && p.Every == 1 {
			p.Every = 0
		}
	}
	return m
}

// maintenancesToSend returns copies of maintenances without the values that MaintenanceGet returns but
// the server rejects.
func maintenancesToSend(maintenances []Maintenance) []Maintenance {
	toSend := make([]Maintenance, len(maintenances))
	for i, m := range maintenances {
		toSend[i] = m.withoutUnusedFilters().withoutUnusedEvery()
		toSend[i].ReturnedHostGroups = nil
	}
	return toSend
}

// MaintenanceCreate creates the maintenances and returns their IDs in the same order. If one of them is
// invalid, none is created.
func (z *zabbixClient) MaintenanceCreate(ctx context.Context, params []Maintenance) (*MaintenanceCreateResponse, error) {

	var result MaintenanceCreateResponse

	err := z.makeRequest(ctx, "maintenance.create", maintenancesToSend(params), &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// MaintenanceUpdate updates the maintenances and returns their IDs in the same order. If one of them is
// invalid, none is changed.
func (z *zabbixClient) MaintenanceUpdate(ctx context.Context, params []Maintenance) (*MaintenanceUpdateResponse, error) {

	var result MaintenanceUpdateResponse

	err := z.makeRequest(ctx, "maintenance.update", maintenancesToSend(params), &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// MaintenanceDelete deletes the maintenances with the given IDs.
func (z *zabbixClient) MaintenanceDelete(ctx context.Context, params []string) (*MaintenanceDeleteResponse, error) {

	var result MaintenanceDeleteResponse

	err := z.makeRequest(ctx, "maintenance.delete", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
