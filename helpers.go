package zabbix

// ---------------------------
// Host status and inventory
// ---------------------------

// HostStatus is whether a host is monitored (`status`).
type HostStatus int

const (
	HostStatusMonitored   HostStatus = 0
	HostStatusUnmonitored HostStatus = 1
	HostStatusTemplate    HostStatus = 3 // read-only; a template, returned with HostGetParams.TemplatedHosts
)

// InventoryMode is how a host's inventory is filled (`inventory_mode`).
type InventoryMode int

const (
	InventoryDisabled InventoryMode = -1
	InventoryManual   InventoryMode = 0
	InventoryAuto     InventoryMode = 1 // items with an inventory link fill it
)

// ---------------------------
// TLS connect and accept
// ---------------------------

// TLSMode is how connections to or from a host or proxy are encrypted (`tls_connect`, `tls_accept`).
// TLS accept fields are a bitmask and take several, e.g. TLSPSK | TLSCert; TLS connect fields take one.
type TLSMode int

const (
	TLSNoEncryption TLSMode = 1
	TLSPSK          TLSMode = 2
	TLSCert         TLSMode = 4
)

// ---------------------------
// IPMI settings
// ---------------------------

// IPMIAuthType is the IPMI authentication algorithm of a host (`ipmi_authtype`).
type IPMIAuthType int

const (
	IPMIAuthDefault IPMIAuthType = -1
	IPMINoAuth      IPMIAuthType = 0
	IPMIMD2         IPMIAuthType = 1
	IPMIMD5         IPMIAuthType = 2
	IPMIStraight    IPMIAuthType = 4
	IPMIOEM         IPMIAuthType = 5
	IPMIRMCPPlus    IPMIAuthType = 6
)

// IPMIPrivilege is the IPMI privilege level of a host (`ipmi_privilege`).
type IPMIPrivilege int

const (
	IPMIPrivilegeCallback IPMIPrivilege = 1
	IPMIPrivilegeUser     IPMIPrivilege = 2
	IPMIPrivilegeOperator IPMIPrivilege = 3
	IPMIPrivilegeAdmin    IPMIPrivilege = 4
	IPMIPrivilegeOEM      IPMIPrivilege = 5
)

// ---------------------------
// Host maintenance status
// ---------------------------

// HostMaintenanceStatus is whether a host is in maintenance now (`maintenance_status`).
type HostMaintenanceStatus int

const (
	HostMaintenanceStatusNone   HostMaintenanceStatus = 0
	HostMaintenanceStatusActive HostMaintenanceStatus = 1
)

// ---------------------------
// Monitoring method
// ---------------------------

// MonitoredBy is what monitors a host (`monitored_by`).
type MonitoredBy int

const (
	MonitoredByServer     MonitoredBy = 0
	MonitoredByProxy      MonitoredBy = 1
	MonitoredByProxyGroup MonitoredBy = 2
)

// ---------------------------
// Availability (read-only)
// ---------------------------

// Availability is whether a host's active checks reach the server (`active_available`). The
// availability of an interface is an InterfaceState.
type Availability int

const (
	AvailabilityUnknown     Availability = 0
	AvailabilityAvailable   Availability = 1
	AvailabilityUnavailable Availability = 2
)
