package zabbix

// ObjectOrigin is where a host, host group or item comes from (`flags`, read-only).
type ObjectOrigin int

const (
	ObjectOriginPlain      ObjectOrigin = 0 // created by a user, or inherited from a template
	ObjectOriginDiscovered ObjectOrigin = 4 // created by low-level discovery (LLD)
)

// DiscoveryStatus is whether LLD still finds a discovered object (`status` of its discovery data).
type DiscoveryStatus int

const (
	DiscoveryStatusDiscovered DiscoveryStatus = 0
	DiscoveryStatusLost       DiscoveryStatus = 1 // no longer discovered
)

// DisableSource is whether LLD disabled a discovered object (`disable_source` of its discovery data).
type DisableSource int

const (
	DisableSourceDefault DisableSource = 0 // not disabled by LLD
	DisableSourceLLD     DisableSource = 1
)
