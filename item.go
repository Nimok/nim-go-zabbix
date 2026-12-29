package zabbix

import (
	"context"
)

// Item represents a Zabbix item.
//
// Fields where 0 or "" is a meaningful value (e.g. Type ItemTypeZabbixAgent, RequestMethod
// ItemRequestMethodGET, an empty Description) are pointers, so they can be sent explicitly and are
// not overwritten unintentionally on update. Set them with new, e.g. Item{Type: new(ItemTypeZabbixAgent)}.
//
// In ItemUpdate, a nil field is left unchanged, and an empty, non-nil list clears the list:
// Tags: []Tag{} removes every tag.
//
// An item from ItemGet can be passed to ItemUpdate, and to ItemCreate to copy it. Both leave out the
// read-only fields and the results of the Select parameters; ItemUpdate also leaves out HostID, because
// an item can't move to another host.
//
// For a copy, fetch the item with Output, SelectTags and SelectPreprocessing set to
// SelectExtendedOutput: what isn't fetched is missing from the copy. Clear ItemID and UUID. On the same
// host, set a new Key and clear InventoryLink, and if the item is inherited from a template, clear
// ValueMapID or set it to a value map of the host. On another host, set HostID and that host's own
// InterfaceID, MasterItemID and ValueMapID.
//
// For an item inherited from a template (TemplateID isn't "0") or discovered by LLD (Flags is
// ObjectOriginDiscovered), pass ItemUpdate only ItemID and the fields to change. The server rejects
// the fields that come from the template or the item prototype, even with an unchanged value.
type Item struct {
	ItemID      string         `json:"itemid,omitempty"`      // read-only; required for update
	HostID      string         `json:"hostid,omitempty"`      // required for create
	InterfaceID string         `json:"interfaceid,omitempty"` // required for agent, SNMP, IPMI, JMX, simple check items etc.
	Name        string         `json:"name,omitempty"`        // required for create
	Key         string         `json:"key_,omitempty"`        // required for create
	Type        *ItemType      `json:"type,omitempty"`        // required for create; e.g. ItemTypeTrapper
	ValueType   *ItemValueType `json:"value_type,omitempty"`  // required for create; e.g. ItemValueTypeText
	Status      *ItemStatus    `json:"status,omitempty"`      // e.g. ItemStatusEnabled or ItemStatusDisabled

	Delay         string             `json:"delay,omitempty"`   // update interval, e.g. "1m"; required for most polled types
	History       string             `json:"history,omitempty"` // e.g. "31d"
	Trends        string             `json:"trends,omitempty"`  // e.g. "365d"; numeric items only
	Units         *string            `json:"units,omitempty"`
	Description   *string            `json:"description,omitempty"`
	ValueMapID    string             `json:"valuemapid,omitempty"`
	InventoryLink *ItemInventoryLink `json:"inventory_link,omitempty"` // host inventory field the item fills, e.g. ItemInventoryLinkOS
	Timeout       *string            `json:"timeout,omitempty"`        // e.g. "5s"; "" uses the global timeout
	LogTimeFmt    *string            `json:"logtimefmt,omitempty"`     // e.g. "yyyy-MM-dd hh:mm:ss"; ItemValueTypeLog only
	UUID          string             `json:"uuid,omitempty"`           // template items only

	MasterItemID string        `json:"master_itemid,omitempty"` // required for ItemTypeDependent
	Params       string        `json:"params,omitempty"`        // formula (calculated), script (script/SSH/telnet), SQL (database monitor)
	TrapperHosts *string       `json:"trapper_hosts,omitempty"` // allowed hosts for trapper / HTTP agent with AllowTraps
	AllowTraps   *ItemOption   `json:"allow_traps,omitempty"`   // HTTP agent; ItemOptionOn also accepts pushed values
	SNMPOID      string        `json:"snmp_oid,omitempty"`      // required for ItemTypeSNMPAgent
	JMXEndpoint  string        `json:"jmx_endpoint,omitempty"`  // service URL for ItemTypeJMXAgent; can't be empty for that type
	IPMISensor   *string       `json:"ipmi_sensor,omitempty"`   // required for ItemTypeIPMIAgent, unless Key is ipmi.get
	AuthType     *ItemAuthType `json:"authtype,omitempty"`      // e.g. ItemHTTPAuthBasic or ItemSSHAuthPublicKey
	Username     *string       `json:"username,omitempty"`
	Password     *string       `json:"password,omitempty"`
	PublicKey    string        `json:"publickey,omitempty"`  // public key file name; required for ItemSSHAuthPublicKey
	PrivateKey   string        `json:"privatekey,omitempty"` // private key file name; required for ItemSSHAuthPublicKey

	// HTTP agent
	URL             string             `json:"url,omitempty"` // required for ItemTypeHTTPAgent
	QueryFields     []ItemNameValue    `json:"query_fields,omitzero"`
	Headers         []ItemNameValue    `json:"headers,omitzero"`
	Posts           *string            `json:"posts,omitempty"`
	PostType        *ItemPostType      `json:"post_type,omitempty"`        // e.g. ItemPostTypeJSON
	RequestMethod   *ItemRequestMethod `json:"request_method,omitempty"`   // e.g. ItemRequestMethodPOST
	RetrieveMode    *ItemRetrieveMode  `json:"retrieve_mode,omitempty"`    // e.g. ItemRetrieveModeHeaders
	OutputFormat    *ItemOutputFormat  `json:"output_format,omitempty"`    // e.g. ItemOutputFormatJSON
	StatusCodes     *string            `json:"status_codes,omitempty"`     // e.g. "200,201-210"
	FollowRedirects *ItemOption        `json:"follow_redirects,omitempty"` // ItemOptionOn (default) or ItemOptionOff
	HTTPProxy       *string            `json:"http_proxy,omitempty"`
	VerifyHost      *ItemOption        `json:"verify_host,omitempty"` // ItemOptionOn or ItemOptionOff (default)
	VerifyPeer      *ItemOption        `json:"verify_peer,omitempty"` // ItemOptionOn or ItemOptionOff (default)
	SSLCertFile     *string            `json:"ssl_cert_file,omitempty"`
	SSLKeyFile      *string            `json:"ssl_key_file,omitempty"`
	SSLKeyPassword  *string            `json:"ssl_key_password,omitempty"`

	// Script
	Parameters []ItemNameValue `json:"parameters,omitzero"`

	// Telemetry query (ItemTypeTelemetryQuery, Zabbix 8.0+). Zabbix returns the defaults for
	// TimeShift, LookbackLimit and Granularity on other item types too.
	Query         *ItemTelemetryQuery `json:"query,omitempty"`          // required for ItemTypeTelemetryQuery; nil for other types
	TimeShift     string              `json:"time_shift,omitempty"`     // e.g. "30s"; default "15s"
	LookbackLimit string              `json:"lookback_limit,omitempty"` // e.g. "1h"; default "10m"
	Granularity   string              `json:"granularity,omitempty"`    // e.g. "1m"; default "15s"; not greater than LookbackLimit

	Tags          []Tag               `json:"tags,omitzero"`
	Preprocessing []ItemPreprocessing `json:"preprocessing,omitzero"`

	// Read-only
	Flags      ObjectOrigin `json:"flags,omitempty"` // ObjectOriginPlain or ObjectOriginDiscovered
	State      ItemState    `json:"state,omitempty"` // e.g. ItemStateNotSupported
	Error      string       `json:"error,omitempty"`
	TemplateID string       `json:"templateid,omitempty"`
	LastClock  int64        `json:"lastclock,omitempty"` // unix ts
	LastNs     int          `json:"lastns,omitempty"`
	LastValue  string       `json:"lastvalue,omitempty"`
	PrevValue  string       `json:"prevvalue,omitempty"`

	// Returned by item.get when the matching Select* parameter is set
	Hosts         []Host             `json:"hosts,omitempty"`         // SelectHosts: the host the item is on, or the template
	Triggers      []Trigger          `json:"triggers,omitempty"`      // SelectTriggers
	Interfaces    []HostInterface    `json:"interfaces,omitempty"`    // SelectInterfaces
	ValueMap      *ValueMap          `json:"valuemap,omitempty"`      // SelectValueMap; nil if the item has no value map
	DiscoveryRule *ItemDiscoveryRule `json:"discoveryRule,omitempty"` // SelectDiscoveryRule; nil if the item was not discovered
	ItemDiscovery *ItemDiscovery     `json:"itemDiscovery,omitempty"` // SelectItemDiscovery (deprecated in 7.4); nil if the item was not discovered
	DiscoveryData *ItemDiscovery     `json:"discoveryData,omitempty"` // SelectDiscoveryData (Zabbix 7.4+); nil if the item was not discovered
	InheritedTags []InheritedTag     `json:"inheritedTags,omitempty"` // SelectInheritedTags (Zabbix 8.0+)

	// Counts of related objects, filled when the select parameter named in the comment is
	// SelectCount ("count"). Read-only: never sent.
	TriggersCount int `json:"-" count:"triggers"` // SelectTriggers
}

// ValueMap is a value map. It belongs to a host or template, and items use it.
type ValueMap struct {
	ValueMapID string            `json:"valuemapid,omitempty"`
	Name       string            `json:"name,omitempty"`
	Mappings   []ValueMapMapping `json:"mappings,omitempty"`
}

// ValueMapMapping is a single value mapping in a value map.
type ValueMapMapping struct {
	Type     ValueMapMappingType `json:"type"` // e.g. ValueMapMappingEquals
	Value    string              `json:"value"`
	NewValue string              `json:"newvalue"`
}

// ItemDiscoveryRule is an LLD rule: the one that created a discovered item, or one of the LLD rules
// of a host, template or host group.
type ItemDiscoveryRule struct {
	ItemID string `json:"itemid,omitempty"`
	HostID string `json:"hostid,omitempty"`
	Name   string `json:"name,omitempty"`
	Key    string `json:"key_,omitempty"`
}

// ItemDiscovery links a discovered item to the item prototype it was created from.
type ItemDiscovery struct {
	ItemDiscoveryID string          `json:"itemdiscoveryid,omitempty"`
	ItemID          string          `json:"itemid,omitempty"`
	ParentItemID    string          `json:"parent_itemid,omitempty"` // ID of the item prototype
	Key             string          `json:"key_,omitempty"`
	LastCheck       int64           `json:"lastcheck,omitempty"`      // unix ts
	Status          DiscoveryStatus `json:"status,omitempty"`         // DiscoveryStatusDiscovered or DiscoveryStatusLost
	TsDelete        int64           `json:"ts_delete,omitempty"`      // unix ts
	TsDisable       int64           `json:"ts_disable,omitempty"`     // unix ts
	DisableSource   DisableSource   `json:"disable_source,omitempty"` // DisableSourceLLD if LLD disabled the item
}

// ItemNameValue is used for HTTP agent headers and query fields, and script item parameters.
type ItemNameValue struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// ItemPreprocessing represents an item preprocessing step.
type ItemPreprocessing struct {
	Type               ItemPreprocessingType         `json:"type"`                 // required
	Params             string                        `json:"params"`               // multiple params separated by "\n"; always sent: ItemPreprocessingPrometheusToJSON requires it but accepts it empty
	ErrorHandler       ItemPreprocessingErrorHandler `json:"error_handler"`        // always sent: most step types require it, and 0 is ItemPreprocessingErrorDefault
	ErrorHandlerParams string                        `json:"error_handler_params"` // for SetValue (may be empty) and SetError; always sent: both require it, and the other handlers accept it empty
}

// Common API return payload for item.create/update/delete.
type ItemIDsResult struct {
	ItemIDs []string `json:"itemids"`
}

type ItemGetParams struct {
	GetParams

	ItemIDs      []string `json:"itemids,omitempty"`
	GroupIDs     []string `json:"groupids,omitempty"`
	TemplateIDs  []string `json:"templateids,omitempty"`
	HostIDs      []string `json:"hostids,omitempty"`
	ProxyIDs     []string `json:"proxyids,omitempty"`
	InterfaceIDs []string `json:"interfaceids,omitempty"`
	GraphIDs     []string `json:"graphids,omitempty"`
	TriggerIDs   []string `json:"triggerids,omitempty"`

	WebItems     *bool  `json:"webitems,omitempty"`  // include web items
	Inherited    *bool  `json:"inherited,omitempty"` // true=only inherited from a template
	Templated    *bool  `json:"templated,omitempty"` // true=only items on templates
	Monitored    *bool  `json:"monitored,omitempty"` // true=only enabled items on monitored hosts
	WithTriggers *bool  `json:"with_triggers,omitempty"`
	Group        string `json:"group,omitempty"` // host group name
	Host         string `json:"host,omitempty"`  // technical host name

	// Tag search rules and tags
	EvalType *TagEvalType `json:"evaltype,omitempty"` // TagEvalTypeAndOr (default) or TagEvalTypeOr
	Tags     []TagFilter  `json:"tags,omitempty"`

	// InheritedTags makes Tags also match the tags of the item's host and templates
	// (Zabbix 8.0+; older servers ignore it and match the item's own tags only).
	InheritedTags *bool `json:"inheritedTags,omitempty"`

	SelectHosts         any `json:"selectHosts,omitempty"`
	SelectInterfaces    any `json:"selectInterfaces,omitempty"`
	SelectTriggers      any `json:"selectTriggers,omitempty"`
	SelectTags          any `json:"selectTags,omitempty"`
	SelectPreprocessing any `json:"selectPreprocessing,omitempty"`
	SelectValueMap      any `json:"selectValueMap,omitempty"`
	SelectDiscoveryRule any `json:"selectDiscoveryRule,omitempty"`
	SelectDiscoveryData any `json:"selectDiscoveryData,omitempty"` // Zabbix 7.4+; result goes to Item.DiscoveryData. 7.0 ignores it.

	// Result goes to Item.ItemDiscovery.
	//
	// Deprecated: Zabbix 7.4 replaced selectItemDiscovery with SelectDiscoveryData; 8.0 still accepts it.
	SelectItemDiscovery any `json:"selectItemDiscovery,omitempty"`
	SelectInheritedTags any `json:"selectInheritedTags,omitempty"` // Zabbix 8.0+; older servers ignore it
}

type ItemCreateResponse = ItemIDsResult

type ItemUpdateResponse = ItemIDsResult

type ItemDeleteResponse = ItemIDsResult

func (z *zabbixClient) ItemGet(ctx context.Context, params ItemGetParams) ([]Item, error) {

	var result []Item

	err := z.makeRequest(ctx, "item.get", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// ItemCount returns the number of items ItemGet would return for params
// (item.get with countOutput).
func (z *zabbixClient) ItemCount(ctx context.Context, params ItemGetParams) (int, error) {
	return z.count(ctx, "item.get", params)
}

// withoutReadOnly clears the fields only the server sets and the results of the Select parameters.
// item.create and item.update reject them.
func (i Item) withoutReadOnly() Item {
	i.Flags, i.State, i.Error, i.TemplateID = 0, 0, "", ""
	i.LastClock, i.LastNs, i.LastValue, i.PrevValue = 0, 0, "", ""
	i.Hosts, i.Triggers, i.Interfaces, i.ValueMap, i.InheritedTags = nil, nil, nil, nil, nil
	i.DiscoveryRule, i.ItemDiscovery, i.DiscoveryData = nil, nil, nil
	return i
}

// ItemCreate creates the items in one request and returns their IDs in the same order. If the server
// rejects one item, it creates none of them.
func (z *zabbixClient) ItemCreate(ctx context.Context, params []Item) (*ItemCreateResponse, error) {
	items := make([]Item, len(params))
	for i, item := range params {
		items[i] = item.withoutReadOnly()
	}

	var result ItemCreateResponse

	err := z.makeRequest(ctx, "item.create", items, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// ItemUpdate updates the items in one request and returns their IDs in the same order. If the server
// rejects one item, it changes none of them.
func (z *zabbixClient) ItemUpdate(ctx context.Context, params []Item) (*ItemUpdateResponse, error) {
	items := make([]Item, len(params))
	for i, item := range params {
		item = item.withoutReadOnly()
		item.HostID = ""
		items[i] = item
	}

	var result ItemUpdateResponse

	err := z.makeRequest(ctx, "item.update", items, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// ItemDelete deletes the items with the given IDs.
func (z *zabbixClient) ItemDelete(ctx context.Context, params []string) (*ItemDeleteResponse, error) {

	var result ItemDeleteResponse

	err := z.makeRequest(ctx, "item.delete", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
