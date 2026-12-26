package zabbix

import (
	"context"
	"encoding/json"
)

type Maintenance struct {
	MaintenanceID string `json:"maintenanceid,omitempty"` // read-only; required for update
	Name          string `json:"name,omitempty"`          // required for create

	ActiveSince int64 `json:"active_since,omitempty"` // required for create; unix ts
	ActiveTill  int64 `json:"active_till,omitempty"`  // required for create; unix ts

	Description     string `json:"description,omitempty"`
	MaintenanceType int    `json:"maintenance_type,omitempty"` // e.g. MaintenanceTypeWithData or MaintenanceTypeNoData
	TagsEvalType    int    `json:"tags_evaltype,omitempty"`    // e.g. MaintenanceTagsEvalTypeAndOr or MaintenanceTagsEvalTypeOr

	HostGroups  []HostGroupRef          `json:"groups,omitempty"`      // required if hosts not set
	Hosts       []HostRef               `json:"hosts,omitempty"`       // required if groups not set
	TimePeriods []MaintenanceTimePeriod `json:"timeperiods,omitempty"` // required for create
	Tags        []MaintenanceProblemTag `json:"tags,omitempty"`        // only for MaintenanceTypeWithData

	// Triggers limits the maintenance to problems of these triggers. Zabbix 8.0+; only for
	// MaintenanceTypeWithData. With Hosts and HostGroups it is one of the targets, at least
	// one of which must be set. maintenance.get fills it when SelectTriggers is set (only the
	// trigger ID is kept). On update, the list replaces the current triggers.
	Triggers []TriggerRef `json:"triggers,omitempty"`
	// EventNames limits the maintenance to problems whose event name matches. Zabbix 8.0+;
	// only for MaintenanceTypeWithData. maintenance.get fills it when SelectEventNames is set.
	// On update, the list replaces the current event names.
	EventNames []MaintenanceEventName `json:"event_names,omitempty"`

	// ReturnedHostGroups holds the host groups returned by maintenance.get with
	// SelectHostGroups (read-only). Zabbix returns them as "hostgroups", while
	// create and update take them as "groups" (HostGroups).
	ReturnedHostGroups []HostGroup `json:"hostgroups,omitempty"`
}

type MaintenanceTimePeriod struct {
	Period         int   `json:"period,omitempty"`          // seconds; default MaintenanceDefaultPeriodSeconds
	TimePeriodType int   `json:"timeperiod_type,omitempty"` // e.g. MaintenanceTimePeriodOneTime, Daily, Weekly, Monthly
	StartDate      int64 `json:"start_date,omitempty"`      // only for one time only; unix ts
	StartTime      int   `json:"start_time,omitempty"`      // seconds since 00:00; daily/weekly/monthly

	Every     int `json:"every,omitempty"`     // monthly week selector (MaintenanceWeekFirst..MaintenanceWeekLast) or interval
	DayOfWeek int `json:"dayofweek,omitempty"` // day bitmask (MaintenanceDayMonday..MaintenanceDaySunday)
	Day       int `json:"day,omitempty"`       // day of month; required for monthly if dayofweek not set
	Month     int `json:"month,omitempty"`     // month bitmask (MaintenanceMonthJanuary..MaintenanceMonthDecember)
}

// MaintenanceProblemTag represents the Zabbix maintenance "problem tag" object.
type MaintenanceProblemTag struct {
	Tag      string `json:"tag"`                // required
	Operator *int   `json:"operator,omitempty"` // e.g. MaintenanceTagOperatorEquals or MaintenanceTagOperatorContains; NotEquals and NotContains need Zabbix 8.0+; nil means the server default (Contains)
	Value    string `json:"value,omitempty"`    // tag value
}

// MaintenanceEventName is a maintenance event name condition (Zabbix 8.0+).
type MaintenanceEventName struct {
	Operator int    `json:"operator,omitempty"` // MaintenanceEventNameOperatorContains (default) or MaintenanceEventNameOperatorNotContains
	Value    string `json:"value"`              // required; the text to match in the event name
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

type MaintenanceGetParams struct {
	GetParameters

	GroupIDs       []string `json:"groupids,omitempty"`
	HostIDs        []string `json:"hostids,omitempty"`
	MaintenanceIDs []string `json:"maintenanceids,omitempty"`
	TriggerIDs     []string `json:"triggerids,omitempty"` // maintenances that target these triggers; Zabbix 8.0+

	SelectHostGroups  any `json:"selectHostGroups,omitempty"` // Result goes to Maintenance.ReturnedHostGroups
	SelectHosts       any `json:"selectHosts,omitempty"`
	SelectTags        any `json:"selectTags,omitempty"`
	SelectTimeperiods any `json:"selectTimeperiods,omitempty"`
	SelectTriggers    any `json:"selectTriggers,omitempty"`   // Zabbix 8.0+; result goes to Maintenance.Triggers
	SelectEventNames  any `json:"selectEventNames,omitempty"` // Zabbix 8.0+; result goes to Maintenance.EventNames
}

// MarshalJSON uses the shared parameters when the maintenance overrides are unset.
func (p MaintenanceGetParams) MarshalJSON() ([]byte, error) {
	type params MaintenanceGetParams
	if p.SelectHosts == nil {
		p.SelectHosts = p.GetParameters.SelectHosts
	}
	if p.SelectTriggers == nil {
		p.SelectTriggers = p.GetParameters.SelectTriggers
	}
	return json.Marshal(params(p))
}

type MaintenanceCreateParams struct {
	Maintenance
}

type MaintenanceUpdateParams struct {
	Maintenance
}

type MaintenanceDeleteParams []string

type MaintenanceCreateResponse = MaintenanceIDsResult

type MaintenanceUpdateResponse = MaintenanceIDsResult

type MaintenanceDeleteResponse = MaintenanceIDsResult

func (z *zabbixClient) MaintenanceGet(ctx context.Context, params MaintenanceGetParams) (*[]Maintenance, error) {

	var result []Maintenance

	err := z.makeRequest(ctx, "maintenance.get", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// MaintenanceCount returns the number of maintenances MaintenanceGet would return for params
// (maintenance.get with countOutput).
func (z *zabbixClient) MaintenanceCount(ctx context.Context, params MaintenanceGetParams) (int, error) {
	return z.count(ctx, "maintenance.get", params)
}

func (z *zabbixClient) MaintenanceCreate(ctx context.Context, params MaintenanceCreateParams) (*MaintenanceCreateResponse, error) {

	var result MaintenanceCreateResponse

	err := z.makeRequest(ctx, "maintenance.create", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (z *zabbixClient) MaintenanceUpdate(ctx context.Context, params MaintenanceUpdateParams) (*MaintenanceUpdateResponse, error) {

	var result MaintenanceUpdateResponse

	err := z.makeRequest(ctx, "maintenance.update", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (z *zabbixClient) MaintenanceDelete(ctx context.Context, params MaintenanceDeleteParams) (*MaintenanceDeleteResponse, error) {

	var result MaintenanceDeleteResponse

	err := z.makeRequest(ctx, "maintenance.delete", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
