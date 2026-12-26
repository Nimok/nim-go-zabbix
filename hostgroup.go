package zabbix

import (
	"context"
	"encoding/json"
)

// Hostgroup represents a host group in Zabbix.
type HostGroup struct {
	GroupID string `json:"groupid,omitempty"` // ID of the host group; read-only, required for update operations
	Name    string `json:"name,omitempty"`    // Name of the host group; required for create operations
	Flags   int    `json:"flags,omitempty"`   // Origin of the host group; read-only
	UUID    string `json:"uuid,omitempty"`    // Universal unique identifier; auto-generated if not provided

	// Returned by hostgroup.get when the matching Select* parameter is set (read-only)
	DiscoveryRules   []ItemDiscoveryRule  `json:"discoveryRules,omitempty"`   // SelectDiscoveryRules: the LLD rules that discovered the group
	DiscoveryData    []HostGroupDiscovery `json:"discoveryData,omitempty"`    // SelectDiscoveryData (Zabbix 7.4+)
	GroupDiscoveries []HostGroupDiscovery `json:"groupDiscoveries,omitempty"` // SelectGroupDiscoveries (deprecated in 7.4; always empty from 7.4 on)

	// Counts of related objects, filled when the select parameter named in the comment is
	// SelectCount ("count"). Read-only: never sent.
	HostsCount int `json:"-" count:"hosts"` // SelectHosts
}

// HostGroupDiscovery links a discovered host group to a host group prototype it was created from.
// A group can be discovered by several prototypes.
type HostGroupDiscovery struct {
	GroupDiscoveryID       string `json:"groupdiscoveryid,omitempty"` // Zabbix 7.4+
	ParentGroupPrototypeID string `json:"parent_group_prototypeid,omitempty"`
	Name                   string `json:"name,omitempty"`      // name of the group prototype, e.g. "web-{#NAME}"
	LastCheck              int64  `json:"lastcheck,omitempty"` // unix ts; before Zabbix 7.4 only
	Status                 int    `json:"status,omitempty"`    // 0 still discovered, 1 no longer discovered
	TsDelete               int64  `json:"ts_delete,omitempty"` // unix ts
}

type HostGroupGetParameters struct {
	GetParameters

	GraphIDs                      []string `json:"graphids,omitempty"`
	GroupIDs                      []string `json:"groupids,omitempty"`
	HostIDs                       []string `json:"hostids,omitempty"`
	MaintenanceIDs                []string `json:"maintenanceids,omitempty"`
	TriggerIDs                    []string `json:"triggerids,omitempty"`
	WithGraphs                    bool     `json:"with_graphs,omitempty"`
	WithGraphPrototypes           bool     `json:"with_graph_prototypes,omitempty"`
	WithHosts                     bool     `json:"with_hosts,omitempty"`
	WithHTTPTests                 bool     `json:"with_httptests,omitempty"`
	WithItems                     bool     `json:"with_items,omitempty"`
	WithItemPrototypes            bool     `json:"with_item_prototypes,omitempty"`
	WithSimpleGraphItemPrototypes bool     `json:"with_simple_graph_item_prototypes,omitempty"`
	WithMonitoredHTTPTests        bool     `json:"with_monitored_httptests,omitempty"`
	WithMonitoredHosts            bool     `json:"with_monitored_hosts,omitempty"`
	WithMonitoredItems            bool     `json:"with_monitored_items,omitempty"`
	WithMonitoredTriggers         bool     `json:"with_monitored_triggers,omitempty"`
	WithSimpleGraphItems          bool     `json:"with_simple_graph_items,omitempty"`
	WithTriggers                  bool     `json:"with_triggers,omitempty"`
	SelectDiscoveryRules          any      `json:"selectDiscoveryRules,omitempty"` // Result goes to HostGroup.DiscoveryRules
	SelectDiscoveryData           any      `json:"selectDiscoveryData,omitempty"`  // Zabbix 7.4+; result goes to HostGroup.DiscoveryData. 7.0 rejects it.
	SelectHostPrototypes          any      `json:"selectHostPrototypes,omitempty"`
	SelectHosts                   any      `json:"selectHosts,omitempty"`
	LimitSelects                  int      `json:"limitSelects,omitempty"`
	SortField                     any      `json:"sortfield,omitempty"`

	// Result goes to HostGroup.GroupDiscoveries.
	//
	// Deprecated: Zabbix 7.4 replaced selectGroupDiscoveries with SelectDiscoveryData. Zabbix 7.4 and 8.0
	// still accept it but always return an empty list.
	SelectGroupDiscoveries any `json:"selectGroupDiscoveries,omitempty"`
}

// MarshalJSON uses the shared parameters when the host-group overrides are unset.
func (p HostGroupGetParameters) MarshalJSON() ([]byte, error) {
	type params HostGroupGetParameters
	if p.SortField == nil && len(p.Sortfield) > 0 {
		p.SortField = p.Sortfield
	}
	if p.SelectHosts == nil {
		p.SelectHosts = p.GetParameters.SelectHosts
	}
	return json.Marshal(params(p))
}

func (z *zabbixClient) HostgroupGet(ctx context.Context, params HostGroupGetParameters) ([]HostGroup, error) {

	var result []HostGroup

	err := z.makeRequest(ctx, "hostgroup.get", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// HostgroupCount returns the number of host groups HostgroupGet would return for params
// (hostgroup.get with countOutput).
func (z *zabbixClient) HostgroupCount(ctx context.Context, params HostGroupGetParameters) (int, error) {
	return z.count(ctx, "hostgroup.get", params)
}
