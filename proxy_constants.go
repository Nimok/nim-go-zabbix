package zabbix

// ProxyOperatingMode is which side opens the connection between proxy and server (`operating_mode`).
type ProxyOperatingMode int

const (
	ProxyOperatingModeActive  ProxyOperatingMode = 0 // the proxy connects to the server
	ProxyOperatingModePassive ProxyOperatingMode = 1 // the server connects to the proxy
)

// ProxyCustomTimeouts is whether a proxy overrides the global item timeouts (`custom_timeouts`).
type ProxyCustomTimeouts int

const (
	ProxyCustomTimeoutsDisabled ProxyCustomTimeouts = 0 // use the global timeouts
	ProxyCustomTimeoutsEnabled  ProxyCustomTimeouts = 1 // use the proxy's Timeout fields
)

// ProxyState is whether a proxy is online (`state`, read-only).
type ProxyState int

const (
	ProxyStateUnknown ProxyState = 0
	ProxyStateOffline ProxyState = 1
	ProxyStateOnline  ProxyState = 2
)

// ProxyCompatibility compares the version of a proxy with the server's (`compatibility`, read-only).
type ProxyCompatibility int

const (
	ProxyCompatibilityUndefined   ProxyCompatibility = 0 // e.g. the proxy has never connected
	ProxyCompatibilityCurrent     ProxyCompatibility = 1 // same major version
	ProxyCompatibilityOutdated    ProxyCompatibility = 2 // older than the server, partially supported
	ProxyCompatibilityUnsupported ProxyCompatibility = 3 // older than the previous LTS release, or newer than the server
)

// ProxyAPMDataCollectionStatus is whether a proxy collects telemetry data (`apm.data_collection_status`, Zabbix 8.0+).
type ProxyAPMDataCollectionStatus int

const (
	ProxyAPMDataCollectionDisabled ProxyAPMDataCollectionStatus = 0
	ProxyAPMDataCollectionEnabled  ProxyAPMDataCollectionStatus = 1
)

// ProxyAPMSignalType is the kind of telemetry a resource attribute is added to (`signal_type`, Zabbix 8.0+).
type ProxyAPMSignalType int

const (
	ProxyAPMSignalTraces  ProxyAPMSignalType = 0
	ProxyAPMSignalMetrics ProxyAPMSignalType = 1
	ProxyAPMSignalLogs    ProxyAPMSignalType = 2
)
