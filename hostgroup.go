package zabbix

import "context"

// HostGroup represents a host group in Zabbix.
type HostGroup struct {
	GroupID string       `json:"groupid,omitempty"` // ID of the host group; read-only, required for update operations
	Name    string       `json:"name,omitempty"`    // Name of the host group; required for create operations
	Flags   ObjectOrigin `json:"flags,omitempty"`   // Origin of the host group: ObjectOriginPlain or ObjectOriginDiscovered; read-only
	UUID    string       `json:"uuid,omitempty"`    // Universal unique identifier; auto-generated if not provided

	// Returned by hostgroup.get when the matching Select* parameter is set (read-only)
	Hosts            []Host               `json:"hosts,omitempty"`            // SelectHosts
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
	GroupDiscoveryID       string          `json:"groupdiscoveryid,omitempty"` // Zabbix 7.4+
	ParentGroupPrototypeID string          `json:"parent_group_prototypeid,omitempty"`
	Name                   string          `json:"name,omitempty"`      // name of the group prototype, e.g. "web-{#NAME}"
	LastCheck              int64           `json:"lastcheck,omitempty"` // unix ts; before Zabbix 7.4 only
	Status                 DiscoveryStatus `json:"status,omitempty"`    // DiscoveryStatusDiscovered or DiscoveryStatusLost
	TsDelete               int64           `json:"ts_delete,omitempty"` // unix ts
}

type HostGroupGetParams struct {
	GetParams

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
	SelectHosts                   any      `json:"selectHosts,omitempty"`
	LimitSelects                  int      `json:"limitSelects,omitempty"`

	// Result goes to HostGroup.GroupDiscoveries.
	//
	// Deprecated: Zabbix 7.4 replaced selectGroupDiscoveries with SelectDiscoveryData. Zabbix 7.4 and 8.0
	// still accept it but always return an empty list.
	SelectGroupDiscoveries any `json:"selectGroupDiscoveries,omitempty"`
}

func (z *zabbixClient) HostGroupGet(ctx context.Context, params HostGroupGetParams) ([]HostGroup, error) {

	var result []HostGroup

	err := z.makeRequest(ctx, "hostgroup.get", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// HostGroupCount returns the number of host groups HostGroupGet would return for params
// (hostgroup.get with countOutput).
func (z *zabbixClient) HostGroupCount(ctx context.Context, params HostGroupGetParams) (int, error) {
	return z.count(ctx, "hostgroup.get", params)
}
