package zabbix

import "context"

// Proxy is a Zabbix proxy.
//
// Fields that can be set to 0 or cleared are pointers, so that nil means unset: the server default on
// create. The server resets the Timeout fields itself when CustomTimeouts becomes disabled.
type Proxy struct {
	ProxyID              string               `json:"proxyid,omitempty"`                // ID of the proxy; read-only, required for update operations
	Name                 string               `json:"name,omitempty"`                   // Name of the proxy; required for create operations
	ProxyGroupID         string               `json:"proxy_groupid,omitempty"`          // ID of the proxy group; 0 if not assigned to any group
	LocalAddress         string               `json:"local_address,omitempty"`          // Address for active agents; required if ProxyGroupID is not 0
	LocalPort            string               `json:"local_port,omitempty"`             // Local proxy port number; default is 10051
	OperatingMode        *ProxyOperatingMode  `json:"operating_mode,omitempty"`         // ProxyOperatingModeActive or ProxyOperatingModePassive; required for create operations
	Description          *string              `json:"description,omitempty"`            // Description of the proxy
	LastAccess           int64                `json:"lastaccess,omitempty"`             // Time when the proxy last connected to the server; read-only
	Address              string               `json:"address,omitempty"`                // IP address or DNS name to connect to; required if OperatingMode is passive
	Port                 string               `json:"port,omitempty"`                   // Port number to connect to; default is 10051
	AllowedAddresses     *string              `json:"allowed_addresses,omitempty"`      // Comma-delimited IP addresses or DNS names of active Zabbix proxy
	TLSConnect           TLSMode              `json:"tls_connect,omitempty"`            // Connections to the proxy: TLSNoEncryption (default), TLSPSK or TLSCert
	TLSAccept            TLSMode              `json:"tls_accept,omitempty"`             // Connections from the proxy: bitmask of TLSNoEncryption (default), TLSPSK and TLSCert
	TLSIssuer            *string              `json:"tls_issuer,omitempty"`             // Certificate issuer
	TLSSubject           *string              `json:"tls_subject,omitempty"`            // Certificate subject
	TLSPSKIdentity       string               `json:"tls_psk_identity,omitempty"`       // PSK identity; write-only, required if TLSConnect or TLSAccept includes PSK
	TLSPSK               string               `json:"tls_psk,omitempty"`                // Pre-shared key (PSK); write-only, required if TLSConnect or TLSAccept includes PSK
	CustomTimeouts       *ProxyCustomTimeouts `json:"custom_timeouts,omitempty"`        // ProxyCustomTimeoutsDisabled (default) or ProxyCustomTimeoutsEnabled
	TimeoutZabbixAgent   string               `json:"timeout_zabbix_agent,omitempty"`   // Timeout for Zabbix agent checks; required if CustomTimeouts is enabled
	TimeoutSimpleCheck   string               `json:"timeout_simple_check,omitempty"`   // Timeout for simple checks; required if CustomTimeouts is enabled
	TimeoutSNMPAgent     string               `json:"timeout_snmp_agent,omitempty"`     // Timeout for SNMP agent checks; required if CustomTimeouts is enabled
	TimeoutExternalCheck string               `json:"timeout_external_check,omitempty"` // Timeout for external checks; required if CustomTimeouts is enabled
	TimeoutDBMonitor     string               `json:"timeout_db_monitor,omitempty"`     // Timeout for database monitoring; required if CustomTimeouts is enabled
	TimeoutHTTPAgent     string               `json:"timeout_http_agent,omitempty"`     // Timeout for HTTP agent checks; required if CustomTimeouts is enabled
	TimeoutSSHAgent      string               `json:"timeout_ssh_agent,omitempty"`      // Timeout for SSH agent checks; required if CustomTimeouts is enabled
	TimeoutTelnetAgent   string               `json:"timeout_telnet_agent,omitempty"`   // Timeout for Telnet agent checks; required if CustomTimeouts is enabled
	TimeoutScript        string               `json:"timeout_script,omitempty"`         // Timeout for script checks; required if CustomTimeouts is enabled
	TimeoutBrowser       string               `json:"timeout_browser,omitempty"`        // Timeout for browser checks; required if CustomTimeouts is enabled
	Version              int                  `json:"version,omitempty"`                // Version of proxy; read-only
	Compatibility        ProxyCompatibility   `json:"compatibility,omitempty"`          // version compatibility with the server, e.g. ProxyCompatibilityOutdated; read-only
	State                ProxyState           `json:"state,omitempty"`                  // e.g. ProxyStateOnline; read-only

	// Timeout for telemetry query checks. Zabbix 8.0+: required if CustomTimeouts is enabled, so code that
	// sets custom timeouts must also set it on 8.0; older servers reject it ("unexpected parameter").
	TimeoutTelemetryQuery string `json:"timeout_telemetry_query,omitempty"`

	// Application performance monitoring settings. Zabbix 8.0+: set on create to configure APM;
	// returned by ProxyGet only with SelectAPM. Older servers reject it ("unexpected parameter").
	APM *ProxyAPM `json:"apm,omitempty"`

	// Hosts the proxy monitors directly, without a proxy group; returned by ProxyGet with SelectHosts.
	// ProxyCreate sends only their HostID, and moves the hosts to the new proxy.
	Hosts []Host `json:"hosts,omitzero"`

	// Hosts the proxy's group has assigned to it; returned by ProxyGet with SelectAssignedHosts (read-only).
	AssignedHosts []Host `json:"assignedHosts,omitempty"`

	// Counts of related objects, filled when the select parameter named in the comment is
	// SelectCount ("count"). Read-only: never sent.
	AssignedHostsCount int `json:"-" count:"assignedHosts"` // SelectAssignedHosts
	HostsCount         int `json:"-" count:"hosts"`         // SelectHosts
}

// ProxyAPM holds a proxy's application performance monitoring (APM) settings (Zabbix 8.0+).
//
// MaxMessagesPerSecond and AdditionalResourceAttributes are only accepted when
// DataCollectionStatus is ProxyAPMDataCollectionEnabled.
type ProxyAPM struct {
	DataCollectionStatus         *ProxyAPMDataCollectionStatus `json:"data_collection_status,omitempty"`        // ProxyAPMDataCollectionDisabled (default) or ProxyAPMDataCollectionEnabled
	MaxMessagesPerSecond         *int                          `json:"max_messages_per_second,omitempty"`       // 0 (default) is unlimited; up to 2147483647
	AdditionalResourceAttributes []ProxyAPMResourceAttribute   `json:"additional_resource_attributes,omitzero"` // added to incoming telemetry; attributes already in the data win
}

// ProxyAPMResourceAttribute is a resource attribute the proxy adds to incoming telemetry data.
type ProxyAPMResourceAttribute struct {
	Key        string             `json:"key"`         // required; unique per SignalType
	Value      string             `json:"value"`       // may be empty; user macros are supported
	SignalType ProxyAPMSignalType `json:"signal_type"` // required; ProxyAPMSignalTraces, ProxyAPMSignalMetrics or ProxyAPMSignalLogs
}

type ProxyGetParams struct {
	GetParams

	ProxyIDs            []string `json:"proxyids,omitempty"`
	ProxyGroupIDs       []string `json:"proxy_groupids,omitempty"`
	SelectAPM           any      `json:"selectApm,omitempty"`           // fills Proxy.APM; Zabbix 8.0+, older servers reject it ("unexpected parameter")
	SelectAssignedHosts any      `json:"selectAssignedHosts,omitempty"` // result goes to Proxy.AssignedHosts
	SelectHosts         any      `json:"selectHosts,omitempty"`         // result goes to Proxy.Hosts
}

type ProxyCreateResponse struct {
	ProxyIDs []string `json:"proxyids"` // IDs of the created proxies
}

type ProxyDeleteResponse struct {
	ProxyIDs []string `json:"proxyids"` // IDs of the deleted proxies
}

func (z *zabbixClient) ProxyGet(ctx context.Context, params ProxyGetParams) ([]Proxy, error) {

	var result []Proxy

	err := z.makeRequest(ctx, "proxy.get", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// ProxyCount returns the number of proxies ProxyGet would return for params
// (proxy.get with countOutput).
func (z *zabbixClient) ProxyCount(ctx context.Context, params ProxyGetParams) (int, error) {
	return z.count(ctx, "proxy.get", params)
}

// withoutUnsettable leaves out what ProxyGet returns and the server never accepts: the properties only
// the server sets, and every property of a host except its ID. It keeps ProxyID, which an update needs.
func (p Proxy) withoutUnsettable() Proxy {
	p.LastAccess, p.Version, p.Compatibility, p.State, p.AssignedHosts = 0, 0, 0, 0, nil
	if p.Hosts != nil {
		hosts := make([]Host, len(p.Hosts))
		for i, h := range p.Hosts {
			hosts[i].HostID = h.HostID
		}
		p.Hosts = hosts
	}
	return p
}

// ProxyCreate creates the proxies in one request and returns their IDs in the same order. If the
// server rejects one of them, it creates none.
//
// To copy a proxy from ProxyGet, clear ProxyID and change Name. Also:
//   - Set Hosts to nil, unless the hosts should move to the copy.
//   - Set TLSPSKIdentity and TLSPSK if the proxy uses a PSK: the server never returns them.
//   - Fetch the proxy with SelectAPM on Zabbix 8.0+. Without it the copy has APM disabled.
func (z *zabbixClient) ProxyCreate(ctx context.Context, params []Proxy) (*ProxyCreateResponse, error) {
	proxies := make([]Proxy, len(params))
	for i, p := range params {
		proxies[i] = p.withoutUnsettable()
	}

	var result ProxyCreateResponse

	err := z.makeRequest(ctx, "proxy.create", proxies, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (z *zabbixClient) ProxyDelete(ctx context.Context, params []string) (*ProxyDeleteResponse, error) {

	var result ProxyDeleteResponse

	err := z.makeRequest(ctx, "proxy.delete", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
