package zabbix

import "context"

// Host represents a Zabbix host object.
//
// In HostUpdate, a nil field is left unchanged. Fields that can be set to 0 or cleared are pointers:
// Description: new("") clears the description. An empty, non-nil list clears the list: Tags: []Tag{}
// removes every tag, and Interfaces: []HostInterface{} every interface. Groups can't be cleared: the
// server rejects an empty list.
type Host struct {
	HostID            string          `json:"hostid,omitempty"`             // ID of the host (read-only; required for update operations)
	Host              string          `json:"host,omitempty"`               // Technical name of the host (required for create operations)
	Description       *string         `json:"description,omitempty"`        // Description of the host
	Flags             int             `json:"flags,omitempty"`              // Origin of the host (0 - plain host; 4 - discovered host) (read-only)
	InventoryMode     *int            `json:"inventory_mode,omitempty"`     // Host inventory population mode: InventoryDisabled (-1), InventoryManual (0) or InventoryAuto (1); nil leaves the server default (disabled) or the current value
	IPMIAuthtype      *int            `json:"ipmi_authtype,omitempty"`      // IPMI authentication algorithm, e.g. IPMIAuthDefault (-1), IPMINoAuth (0) or IPMIMD5; nil leaves the server default (-1) or the current value
	IPMIPassword      *string         `json:"ipmi_password,omitempty"`      // IPMI password
	IPMIPrivilege     int             `json:"ipmi_privilege,omitempty"`     // IPMI privilege level (1 - callback; 2 - user; 3 - operator; 4 - admin; 5 - OEM)
	IPMIUsername      *string         `json:"ipmi_username,omitempty"`      // IPMI username
	MaintenanceFrom   int64           `json:"maintenance_from,omitempty"`   // Starting time of the effective maintenance (read-only)
	MaintenanceStatus int             `json:"maintenance_status,omitempty"` // Effective maintenance status (0 - no maintenance; 1 - maintenance in effect) (read-only)
	MaintenanceType   MaintenanceType `json:"maintenance_type,omitempty"`   // Effective maintenance type, e.g. MaintenanceTypeNoData (read-only)
	MaintenanceID     string          `json:"maintenanceid,omitempty"`      // ID of the maintenance currently in effect on the host (read-only)
	Name              string          `json:"name,omitempty"`               // Visible name of the host (defaults to 'host' property value)
	MonitoredBy       *int            `json:"monitored_by,omitempty"`       // Source used to monitor the host (0 - Zabbix server; 1 - Proxy; 2 - Proxy group)
	ProxyID           string          `json:"proxyid,omitempty"`            // ID of the proxy monitoring the host (required if 'monitored_by' is set to Proxy)
	ProxyGroupID      string          `json:"proxy_groupid,omitempty"`      // ID of the proxy group monitoring the host (required if 'monitored_by' is set to Proxy group)
	Status            *int            `json:"status,omitempty"`             // Status and function of the host (0 - monitored; 1 - unmonitored)
	TlsConnect        TLSMode         `json:"tls_connect,omitempty"`        // Connections to host: TLSNoEncryption (default), TLSPSK or TLSCert
	TlsAccept         TLSMode         `json:"tls_accept,omitempty"`         // Connections from host: bitmask of TLSNoEncryption (default), TLSPSK and TLSCert
	TlsIssuer         *string         `json:"tls_issuer,omitempty"`         // Certificate issuer
	TlsSubject        *string         `json:"tls_subject,omitempty"`        // Certificate subject
	TlsPSKIdentity    string          `json:"tls_psk_identity,omitempty"`   // PSK identity (write-only; required if 'tls_connect' is PSK or 'tls_accept' includes PSK)
	TlsPSK            string          `json:"tls_psk,omitempty"`            // Pre-shared key (PSK) (write-only; required if 'tls_connect' is PSK or 'tls_accept' includes PSK)
	ActiveAvailable   int             `json:"active_available,omitempty"`   // Host active interface availability status (0 - unknown; 1 - available; 2 - not available) (read-only)
	AssignedProxyID   string          `json:"assigned_proxyid,omitempty"`   // ID of the proxy assigned by Zabbix server if monitored by a proxy group (read-only)
	Interfaces        []HostInterface `json:"interfaces,omitzero"`          // Interfaces associated with the host
	Groups            []HostGroup     `json:"groups,omitzero"`              // Host groups to set on create or update (write-only; required for create operations)
	HostGroups        []HostGroup     `json:"hostgroups,omitempty"`         // Host groups the host belongs to, as returned by host.get with SelectHostGroups (read-only)
	Tags              []Tag           `json:"tags,omitzero"`                // Tags associated with the host
	Templates         []Template      `json:"templates,omitzero"`           // Templates linked to the host
	Macros            []Macro         `json:"macros,omitzero"`              // User macros created for the host
	Inventory         *Inventory      `json:"inventory,omitempty"`          // Inventory properties of the host

	// Returned by host.get when the matching Select* parameter is set (read-only)
	DiscoveryData  *HostDiscovery      `json:"discoveryData,omitempty"`  // SelectDiscoveryData (Zabbix 7.4+); nil if the host was not discovered
	HostDiscovery  *HostDiscovery      `json:"hostDiscovery,omitempty"`  // SelectHostDiscovery (deprecated in 7.4); nil if the host was not discovered
	DiscoveryRules []ItemDiscoveryRule `json:"discoveryRules,omitempty"` // SelectDiscoveryRules (Zabbix 7.4+): the host's LLD rules
	Discoveries    []ItemDiscoveryRule `json:"discoveries,omitempty"`    // SelectDiscoveries (deprecated in 7.4): the host's LLD rules

	// Counts of related objects, filled when the select parameter named in the comment is
	// SelectCount ("count"). Read-only: never sent.
	DiscoveriesCount     int `json:"-" count:"discoveries"`     // SelectDiscoveries
	DiscoveryRulesCount  int `json:"-" count:"discoveryRules"`  // SelectDiscoveryRules
	GraphsCount          int `json:"-" count:"graphs"`          // SelectGraphs
	HttpTestsCount       int `json:"-" count:"httpTests"`       // SelectHttpTests
	InterfacesCount      int `json:"-" count:"interfaces"`      // SelectInterfaces
	ItemsCount           int `json:"-" count:"items"`           // SelectItems
	ParentTemplatesCount int `json:"-" count:"parentTemplates"` // SelectParentTemplates
	TriggersCount        int `json:"-" count:"triggers"`        // SelectTriggers
}

// HostDiscovery links a discovered host to the host prototype it was created from.
// Zabbix 7.4 and later return fewer fields: no HostID, ParentItemID or LastCheck.
type HostDiscovery struct {
	HostID        string `json:"hostid,omitempty"`
	ParentHostID  string `json:"parent_hostid,omitempty"` // ID of the host prototype
	ParentItemID  string `json:"parent_itemid,omitempty"`
	Host          string `json:"host,omitempty"`       // technical name of the host prototype, e.g. "web-{#NAME}"
	LastCheck     int64  `json:"lastcheck,omitempty"`  // unix ts
	Status        int    `json:"status,omitempty"`     // 0 still discovered, 1 no longer discovered
	TsDelete      int64  `json:"ts_delete,omitempty"`  // unix ts
	TsDisable     int64  `json:"ts_disable,omitempty"` // unix ts
	DisableSource int    `json:"disable_source,omitempty"`
}

type HostGetParameters struct {
	GetParams

	HostIDs                []string          `json:"hostids,omitempty"`
	GroupIDs               []string          `json:"groupids,omitempty"`
	DServiceIDs            []string          `json:"dserviceids,omitempty"`
	GraphIDs               []string          `json:"graphids,omitempty"`
	HttpTestIDs            []string          `json:"httptestids,omitempty"`
	InterfaceIDs           []string          `json:"interfaceids,omitempty"`
	ItemIDs                []string          `json:"itemids,omitempty"`
	MaintenanceIDs         []string          `json:"maintenanceids,omitempty"`
	MonitoredHosts         bool              `json:"monitored_hosts,omitempty"`
	ProxyIDs               []string          `json:"proxyids,omitempty"`
	TemplatedHosts         bool              `json:"templated_hosts,omitempty"`
	TemplateIDs            []string          `json:"templateids,omitempty"`
	TriggerIDs             []string          `json:"triggerids,omitempty"`
	WithItems              bool              `json:"with_items,omitempty"`
	WithGraphs             bool              `json:"with_graphs,omitempty"`
	WithHttpTests          bool              `json:"with_httptests,omitempty"`
	WithMonitoredHttpTests bool              `json:"with_monitored_httptests,omitempty"`
	WithMonitoredItems     bool              `json:"with_monitored_items,omitempty"`
	WithMonitoredTriggers  bool              `json:"with_monitored_triggers,omitempty"`
	WithSimpleGraphItems   bool              `json:"with_simple_graph_items,omitempty"`
	WithTriggers           bool              `json:"with_triggers,omitempty"`
	SelectHostGroups       any               `json:"selectHostGroups,omitempty"`    // Result goes to Host.HostGroups
	SelectDiscoveryData    any               `json:"selectDiscoveryData,omitempty"` // Zabbix 7.4+; result goes to Host.DiscoveryData. 7.0 ignores it.
	SelectDiscoveryRule    any               `json:"selectDiscoveryRule,omitempty"`
	SelectDiscoveryRules   any               `json:"selectDiscoveryRules,omitempty"` // Zabbix 7.4+; result goes to Host.DiscoveryRules. 7.0 ignores it.
	SelectGraphs           any               `json:"selectGraphs,omitempty"`
	SelectHttpTests        any               `json:"selectHttpTests,omitempty"`
	SelectInterfaces       any               `json:"selectInterfaces,omitempty"`
	SelectInventory        any               `json:"selectInventory,omitempty"`
	SelectItems            any               `json:"selectItems,omitempty"`
	SelectMacros           any               `json:"selectMacros,omitempty"`
	SelectParentTemplates  any               `json:"selectParentTemplates,omitempty"`
	SelectTriggers         any               `json:"selectTriggers,omitempty"`
	LimitSelects           int               `json:"limitSelects,omitempty"`
	SearchInventory        map[string]string `json:"searchInventory,omitempty"`

	// Result goes to Host.Discoveries.
	//
	// Deprecated: Zabbix 7.4 replaced selectDiscoveries with SelectDiscoveryRules; 8.0 still accepts it.
	SelectDiscoveries any `json:"selectDiscoveries,omitempty"`

	// Result goes to Host.HostDiscovery.
	//
	// Deprecated: Zabbix 7.4 replaced selectHostDiscovery with SelectDiscoveryData; 8.0 still accepts it.
	SelectHostDiscovery any `json:"selectHostDiscovery,omitempty"`
}

type HostMassAddParams struct {
	Hosts      []Host          `json:"hosts"`
	Groups     []HostGroup     `json:"groups,omitempty"`
	Interfaces []HostInterface `json:"interfaces,omitempty"`
	Macros     []Macro         `json:"macros,omitempty"`
	Templates  []Template      `json:"templates,omitempty"`
}

type HostCreateResponse struct {
	HostIDs []string `json:"hostids"` // IDs of the created hosts, in the order given
}

type HostDeleteResponse struct {
	HostIDs []string `json:"hostids"` // IDs of the deleted hosts
}

type HostUpdateResponse struct {
	HostIDs []string `json:"hostids"` // IDs of the updated hosts, in the order given
}

type HostMassAddResponse struct {
	HostIDs []string `json:"hostids"` // IDs of the created hosts
}

// withoutUnusedInventory leaves out an Inventory with nothing set when the inventory is disabled.
// HostGet returns one with empty properties, but the server rejects any property for that mode. An
// Inventory with a value is still sent, so the server reports it.
func (h Host) withoutUnusedInventory() Host {
	if h.InventoryMode != nil && *h.InventoryMode == InventoryDisabled && h.Inventory != nil && h.Inventory.isEmpty() {
		h.Inventory = nil
	}
	return h
}

// forWrite returns the host as HostCreate and HostUpdate send it. The caller's host stays as it is.
func (h Host) forWrite() Host {
	h = h.withoutUnusedInventory()
	h.Interfaces = interfacesWithoutStatus(h.Interfaces)
	return h
}

// HostCreate creates the hosts in one request and returns their IDs in the order given. If one of
// them is rejected, none is created.
func (z *zabbixClient) HostCreate(ctx context.Context, params []Host) (*HostCreateResponse, error) {
	hosts := make([]Host, len(params))
	for i, h := range params {
		h = h.forWrite()
		h.Macros = macrosWithoutIDs(h.Macros)
		hosts[i] = h
	}

	var result HostCreateResponse

	err := z.makeRequest(ctx, "host.create", hosts, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (z *zabbixClient) HostDelete(ctx context.Context, params []string) (*HostDeleteResponse, error) {

	var result HostDeleteResponse

	err := z.makeRequest(ctx, "host.delete", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// HostUpdate changes the hosts in one request and returns their IDs in the order given. If one of
// them is rejected, none is changed.
func (z *zabbixClient) HostUpdate(ctx context.Context, params []Host) (*HostUpdateResponse, error) {
	hosts := make([]Host, len(params))
	for i, h := range params {
		hosts[i] = h.forWrite()
	}

	var result HostUpdateResponse

	err := z.makeRequest(ctx, "host.update", hosts, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (z *zabbixClient) HostGet(ctx context.Context, params HostGetParameters) ([]Host, error) {

	var result []Host

	err := z.makeRequest(ctx, "host.get", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// HostCount returns the number of hosts HostGet would return for params
// (host.get with countOutput).
func (z *zabbixClient) HostCount(ctx context.Context, params HostGetParameters) (int, error) {
	return z.count(ctx, "host.get", params)
}

func (z *zabbixClient) HostMassAdd(ctx context.Context, params HostMassAddParams) (*HostMassAddResponse, error) {
	params.Interfaces = interfacesWithoutStatus(params.Interfaces)
	params.Macros = macrosWithoutIDs(params.Macros)

	var result HostMassAddResponse

	err := z.makeRequest(ctx, "host.massadd", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
