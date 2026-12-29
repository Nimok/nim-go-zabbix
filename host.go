package zabbix

import (
	"context"
	"fmt"
	"slices"
)

// Host represents a Zabbix host object.
//
// In HostUpdate, a nil field is left unchanged. Fields that can be set to 0 or cleared are pointers:
// Description: new("") clears the description. An empty, non-nil list clears the list: Tags: []Tag{}
// removes every tag, and Interfaces: []HostInterface{} every interface. Groups can't be cleared: the
// server rejects an empty list. A list that is set replaces the current one: Templates with one
// template unlinks all others. Use HostMassAdd to add to the lists instead.
//
// The fields marked read-only are never sent, so a host from HostGet can be passed back. HostGet
// returns the linked templates in ParentTemplates and the host groups in HostGroups, while create and
// update take them in Templates and Groups. An update of a fetched host therefore leaves both as they
// are, even if you change ParentTemplates or HostGroups. To change them, set Templates or Groups to the
// complete new list.
//
// To copy a host with its templates and groups, set Templates to ParentTemplates and Groups to
// HostGroups; only their IDs are sent. Fetch the host with SelectInterfaces, SelectTags, SelectMacros
// and SelectInventory too: what isn't fetched is missing from the copy. Set the values of secret macros
// and the PSK again, because the server never returns them. A copy never has the value maps, items,
// triggers, graphs and web scenarios of the host itself, nor inventory properties that Inventory has no
// field for.
//
// Of a host that low-level discovery created (Flags is ObjectOriginDiscovered), the server only lets
// HostUpdate change Status, Description, Tags, Macros, Inventory and Templates. It rejects any other
// field, even when the value is the same, so don't pass such a host back as a whole.
type Host struct {
	HostID            string                `json:"hostid,omitempty"`             // ID of the host; required for update operations, ignored by HostCreate
	Host              string                `json:"host,omitempty"`               // Technical name of the host (required for create operations)
	Description       *string               `json:"description,omitempty"`        // Description of the host
	Flags             ObjectOrigin          `json:"flags,omitempty"`              // Origin of the host: ObjectOriginPlain or ObjectOriginDiscovered (read-only)
	InventoryMode     *InventoryMode        `json:"inventory_mode,omitempty"`     // InventoryDisabled, InventoryManual or InventoryAuto; nil leaves the server default (disabled) or the current value
	IPMIAuthType      *IPMIAuthType         `json:"ipmi_authtype,omitempty"`      // IPMI authentication algorithm, e.g. IPMINoAuth or IPMIMD5; nil leaves the server default (IPMIAuthDefault) or the current value
	IPMIPassword      *string               `json:"ipmi_password,omitempty"`      // IPMI password
	IPMIPrivilege     IPMIPrivilege         `json:"ipmi_privilege,omitempty"`     // IPMI privilege level, e.g. IPMIPrivilegeAdmin; the server default is IPMIPrivilegeUser
	IPMIUsername      *string               `json:"ipmi_username,omitempty"`      // IPMI username
	MaintenanceFrom   int64                 `json:"maintenance_from,omitempty"`   // Starting time of the effective maintenance (read-only)
	MaintenanceStatus HostMaintenanceStatus `json:"maintenance_status,omitempty"` // HostMaintenanceStatusNone or HostMaintenanceStatusActive (read-only)
	MaintenanceType   MaintenanceType       `json:"maintenance_type,omitempty"`   // Effective maintenance type, e.g. MaintenanceTypeNoData (read-only)
	MaintenanceID     string                `json:"maintenanceid,omitempty"`      // ID of the maintenance currently in effect on the host (read-only)
	Name              string                `json:"name,omitempty"`               // Visible name of the host (defaults to 'host' property value)
	MonitoredBy       *MonitoredBy          `json:"monitored_by,omitempty"`       // What monitors the host: MonitoredByServer (default), MonitoredByProxy or MonitoredByProxyGroup
	ProxyID           string                `json:"proxyid,omitempty"`            // ID of the proxy monitoring the host (required if 'monitored_by' is set to Proxy)
	ProxyGroupID      string                `json:"proxy_groupid,omitempty"`      // ID of the proxy group monitoring the host (required if 'monitored_by' is set to Proxy group)
	Status            *HostStatus           `json:"status,omitempty"`             // HostStatusMonitored (default) or HostStatusUnmonitored
	TLSConnect        TLSMode               `json:"tls_connect,omitempty"`        // Connections to host: TLSNoEncryption (default), TLSPSK or TLSCert
	TLSAccept         TLSMode               `json:"tls_accept,omitempty"`         // Connections from host: bitmask of TLSNoEncryption (default), TLSPSK and TLSCert
	TLSIssuer         *string               `json:"tls_issuer,omitempty"`         // Certificate issuer
	TLSSubject        *string               `json:"tls_subject,omitempty"`        // Certificate subject
	TLSPSKIdentity    string                `json:"tls_psk_identity,omitempty"`   // PSK identity (write-only; required if 'tls_connect' is PSK or 'tls_accept' includes PSK)
	TLSPSK            string                `json:"tls_psk,omitempty"`            // Pre-shared key (PSK) (write-only; required if 'tls_connect' is PSK or 'tls_accept' includes PSK)
	ActiveAvailable   Availability          `json:"active_available,omitempty"`   // Availability of active checks, e.g. AvailabilityAvailable (read-only)
	AssignedProxyID   string                `json:"assigned_proxyid,omitempty"`   // ID of the proxy assigned by Zabbix server if monitored by a proxy group (read-only)
	Interfaces        []HostInterface       `json:"interfaces,omitzero"`          // Interfaces associated with the host
	Groups            []HostGroup           `json:"groups,omitzero"`              // Host groups to set on create, or to replace the current ones with on update; only GroupID is sent (write-only: HostGet fills HostGroups; required for create operations)
	HostGroups        []HostGroup           `json:"hostgroups,omitempty"`         // Host groups the host belongs to, as returned by host.get with SelectHostGroups (read-only: change Groups instead)
	Tags              []Tag                 `json:"tags,omitzero"`                // Tags associated with the host; HostGet fills them with SelectTags
	Templates         []Template            `json:"templates,omitzero"`           // Templates to link on create, or to replace the current ones with on update; only TemplateID is sent (write-only: HostGet fills ParentTemplates)
	Macros            []Macro               `json:"macros,omitzero"`              // User macros created for the host
	Inventory         *Inventory            `json:"inventory,omitempty"`          // Inventory properties of the host

	// Returned by host.get when the matching Select* parameter is set (read-only)
	ParentTemplates []Template          `json:"parentTemplates,omitempty"` // SelectParentTemplates: the templates linked to the host; change Templates instead
	Items           []Item              `json:"items,omitempty"`           // SelectItems
	Triggers        []Trigger           `json:"triggers,omitempty"`        // SelectTriggers
	Graphs          []Graph             `json:"graphs,omitempty"`          // SelectGraphs
	HTTPTests       []HTTPTest          `json:"httpTests,omitempty"`       // SelectHTTPTests
	DiscoveryData   *HostDiscovery      `json:"discoveryData,omitempty"`   // SelectDiscoveryData (Zabbix 7.4+); nil if the host was not discovered
	HostDiscovery   *HostDiscovery      `json:"hostDiscovery,omitempty"`   // SelectHostDiscovery (deprecated in 7.4); nil if the host was not discovered
	DiscoveryRules  []ItemDiscoveryRule `json:"discoveryRules,omitempty"`  // SelectDiscoveryRules (Zabbix 7.4+): the host's LLD rules
	Discoveries     []ItemDiscoveryRule `json:"discoveries,omitempty"`     // SelectDiscoveries (deprecated in 7.4): the host's LLD rules

	// Counts of related objects, filled when the select parameter named in the comment is
	// SelectCount ("count"). Read-only: never sent.
	DiscoveriesCount     int `json:"-" count:"discoveries"`     // SelectDiscoveries
	DiscoveryRulesCount  int `json:"-" count:"discoveryRules"`  // SelectDiscoveryRules
	GraphsCount          int `json:"-" count:"graphs"`          // SelectGraphs
	HTTPTestsCount       int `json:"-" count:"httpTests"`       // SelectHTTPTests
	InterfacesCount      int `json:"-" count:"interfaces"`      // SelectInterfaces
	ItemsCount           int `json:"-" count:"items"`           // SelectItems
	ParentTemplatesCount int `json:"-" count:"parentTemplates"` // SelectParentTemplates
	TriggersCount        int `json:"-" count:"triggers"`        // SelectTriggers
}

// HostDiscovery links a discovered host to the host prototype it was created from.
// Zabbix 7.4 and later return fewer fields: no HostID, ParentItemID or LastCheck.
type HostDiscovery struct {
	HostID        string          `json:"hostid,omitempty"`
	ParentHostID  string          `json:"parent_hostid,omitempty"` // ID of the host prototype
	ParentItemID  string          `json:"parent_itemid,omitempty"`
	Host          string          `json:"host,omitempty"`           // technical name of the host prototype, e.g. "web-{#NAME}"
	LastCheck     int64           `json:"lastcheck,omitempty"`      // unix ts
	Status        DiscoveryStatus `json:"status,omitempty"`         // DiscoveryStatusDiscovered or DiscoveryStatusLost
	TsDelete      int64           `json:"ts_delete,omitempty"`      // unix ts
	TsDisable     int64           `json:"ts_disable,omitempty"`     // unix ts
	DisableSource DisableSource   `json:"disable_source,omitempty"` // DisableSourceLLD if discovery disabled the host
}

type HostGetParams struct {
	GetParams

	HostIDs                []string          `json:"hostids,omitempty"`
	GroupIDs               []string          `json:"groupids,omitempty"`
	DServiceIDs            []string          `json:"dserviceids,omitempty"`
	GraphIDs               []string          `json:"graphids,omitempty"`
	HTTPTestIDs            []string          `json:"httptestids,omitempty"`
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
	WithHTTPTests          bool              `json:"with_httptests,omitempty"`
	WithMonitoredHTTPTests bool              `json:"with_monitored_httptests,omitempty"`
	WithMonitoredItems     bool              `json:"with_monitored_items,omitempty"`
	WithMonitoredTriggers  bool              `json:"with_monitored_triggers,omitempty"`
	WithSimpleGraphItems   bool              `json:"with_simple_graph_items,omitempty"`
	WithTriggers           bool              `json:"with_triggers,omitempty"`
	SelectHostGroups       any               `json:"selectHostGroups,omitempty"`     // Result goes to Host.HostGroups
	SelectDiscoveryData    any               `json:"selectDiscoveryData,omitempty"`  // Zabbix 7.4+; result goes to Host.DiscoveryData. 7.0 ignores it.
	SelectDiscoveryRules   any               `json:"selectDiscoveryRules,omitempty"` // Zabbix 7.4+; result goes to Host.DiscoveryRules. 7.0 ignores it.
	SelectGraphs           any               `json:"selectGraphs,omitempty"`
	SelectHTTPTests        any               `json:"selectHttpTests,omitempty"`
	SelectInterfaces       any               `json:"selectInterfaces,omitempty"`
	SelectInventory        any               `json:"selectInventory,omitempty"`
	SelectItems            any               `json:"selectItems,omitempty"`
	SelectMacros           any               `json:"selectMacros,omitempty"`
	SelectParentTemplates  any               `json:"selectParentTemplates,omitempty"` // Result goes to Host.ParentTemplates
	SelectTags             any               `json:"selectTags,omitempty"`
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
	Hosts      []Host          `json:"hosts"`            // the hosts to add to; only HostID is sent
	Groups     []HostGroup     `json:"groups,omitempty"` // only GroupID is sent
	Interfaces []HostInterface `json:"interfaces,omitempty"`
	Macros     []Macro         `json:"macros,omitempty"`
	Templates  []Template      `json:"templates,omitempty"` // only TemplateID is sent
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
	HostIDs []string `json:"hostids"` // IDs of the hosts that were given
}

// withoutReadOnly clears the fields only HostGet fills. The server doesn't ignore them all: it stores,
// for example, the flags and maintenance status it is sent.
func (h Host) withoutReadOnly() Host {
	h.Flags, h.ActiveAvailable, h.AssignedProxyID = 0, 0, ""
	h.MaintenanceID, h.MaintenanceStatus, h.MaintenanceType, h.MaintenanceFrom = "", 0, 0, 0
	h.HostGroups, h.ParentTemplates = nil, nil
	h.Items, h.Triggers, h.Graphs, h.HTTPTests = nil, nil, nil, nil
	h.DiscoveryData, h.HostDiscovery, h.DiscoveryRules, h.Discoveries = nil, nil, nil, nil
	return h
}

// groupIDsOnly returns groups with only their GroupID, the one property the server accepts for a
// host's groups. A nil list stays nil and an empty one stays empty.
func groupIDsOnly(groups []HostGroup) []HostGroup {
	groups = slices.Clone(groups)
	for i, g := range groups {
		groups[i] = HostGroup{GroupID: g.GroupID}
	}
	return groups
}

// templateIDsOnly returns templates with only their TemplateID, the one property the server accepts
// for a host's templates. A nil list stays nil ("unchanged" in HostUpdate) and an empty one stays
// empty ("unlink all").
func templateIDsOnly(templates []Template) []Template {
	templates = slices.Clone(templates)
	for i, t := range templates {
		templates[i] = Template{TemplateID: t.TemplateID}
	}
	return templates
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
	h = h.withoutReadOnly().withoutUnusedInventory()
	h.Interfaces = interfacesWithoutReadOnly(h.Interfaces)
	h.Groups = groupIDsOnly(h.Groups)
	h.Templates = templateIDsOnly(h.Templates)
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

// foreignInterface returns an error if an interface has the ID of an interface of another host. The
// server doesn't report that: it skips the interface and deletes the host's own.
func (h Host) foreignInterface() error {
	for _, i := range h.Interfaces {
		if i.InterfaceID != "" && i.HostID != "" && i.HostID != h.HostID {
			return fmt.Errorf("host %q: interface %q belongs to host %q; clear its InterfaceID to add a copy of it", h.HostID, i.InterfaceID, i.HostID)
		}
	}
	return nil
}

// HostUpdate changes the hosts in one request and returns their IDs in the order given. If one of
// them is rejected, none is changed.
//
// It returns an error, and sends nothing, if an interface has an InterfaceID and the HostID of another
// host.
func (z *zabbixClient) HostUpdate(ctx context.Context, params []Host) (*HostUpdateResponse, error) {
	hosts := make([]Host, len(params))
	for i, h := range params {
		if err := h.foreignInterface(); err != nil {
			return nil, err
		}
		hosts[i] = h.forWrite()
	}

	var result HostUpdateResponse

	err := z.makeRequest(ctx, "host.update", hosts, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (z *zabbixClient) HostGet(ctx context.Context, params HostGetParams) ([]Host, error) {

	var result []Host

	err := z.makeRequest(ctx, "host.get", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// HostCount returns the number of hosts HostGet would return for params
// (host.get with countOutput).
func (z *zabbixClient) HostCount(ctx context.Context, params HostGetParams) (int, error) {
	return z.count(ctx, "host.get", params)
}

// HostMassAdd adds groups, interfaces, macros and templates to the hosts. It keeps what they already have.
func (z *zabbixClient) HostMassAdd(ctx context.Context, params HostMassAddParams) (*HostMassAddResponse, error) {
	params.Hosts = slices.Clone(params.Hosts)
	for i, h := range params.Hosts {
		params.Hosts[i] = Host{HostID: h.HostID} // the server rejects every other property
	}
	params.Groups = groupIDsOnly(params.Groups)
	params.Templates = templateIDsOnly(params.Templates)
	params.Interfaces = interfacesWithoutReadOnly(params.Interfaces)
	params.Macros = macrosWithoutIDs(params.Macros)

	var result HostMassAddResponse

	err := z.makeRequest(ctx, "host.massadd", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
