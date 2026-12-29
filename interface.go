package zabbix

import (
	"context"
	"slices"
)

// InterfaceType represents the type of interface.
type InterfaceType int

const (
	InterfaceTypeAgent InterfaceType = 1
	InterfaceTypeSNMP  InterfaceType = 2
	InterfaceTypeIPMI  InterfaceType = 3
	InterfaceTypeJMX   InterfaceType = 4
)

// UseIPOption indicates whether to use IP or DNS for the connection.
type UseIPOption int

const (
	UseIPOptionDNS UseIPOption = 0 // Connect using host DNS name
	UseIPOptionIP  UseIPOption = 1 // Connect using host IP address
)

// MainInterface indicates whether the interface is the default for its type.
type MainInterface int

const (
	MainInterfaceNo  MainInterface = 0 // Not default
	MainInterfaceYes MainInterface = 1 // Default
)

// InterfaceState represents the availability state of the interface.
type InterfaceState int

const (
	InterfaceStateUnknown     InterfaceState = 0 // Default
	InterfaceStateAvailable   InterfaceState = 1
	InterfaceStateUnavailable InterfaceState = 2
)

// SNMP Version Type
type SNMPVersion int

const (
	SNMPv1  SNMPVersion = 1
	SNMPv2c SNMPVersion = 2
	SNMPv3  SNMPVersion = 3
)

// Bulk Request Type
type BulkSetting int

const (
	BulkDisabled BulkSetting = 0
	BulkEnabled  BulkSetting = 1
)

// SNMPv3 Security Level Type
type SecurityLevel int

const (
	SecurityLevelNoAuthNoPriv SecurityLevel = 0
	SecurityLevelAuthNoPriv   SecurityLevel = 1
	SecurityLevelAuthPriv     SecurityLevel = 2
)

// SNMPv3 Auth Protocol Type
type AuthProtocol int

const (
	AuthProtocolMD5    AuthProtocol = 0
	AuthProtocolSHA1   AuthProtocol = 1
	AuthProtocolSHA224 AuthProtocol = 2
	AuthProtocolSHA256 AuthProtocol = 3
	AuthProtocolSHA384 AuthProtocol = 4
	AuthProtocolSHA512 AuthProtocol = 5
)

// SNMPv3 Privacy Protocol Type
type PrivProtocol int

const (
	PrivProtocolDES     PrivProtocol = 0
	PrivProtocolAES128  PrivProtocol = 1
	PrivProtocolAES192  PrivProtocol = 2
	PrivProtocolAES256  PrivProtocol = 3
	PrivProtocolAES192C PrivProtocol = 4
	PrivProtocolAES256C PrivProtocol = 5
)

// HostInterface represents a host interface in Zabbix.
//
// The fields marked read-only are never sent, so an interface from HostInterfaceGet can be passed back.
// Its InterfaceID is only valid on the host it came from: clear it to copy the interface to another host.
// Available, DisableUntil, Error and ErrorsFrom are the server's polling status.
type HostInterface struct {
	InterfaceID  string           `json:"interfaceid,omitempty"`   // Required for update operations
	HostID       string           `json:"hostid"`                  // Required for create operations
	Type         InterfaceType    `json:"type"`                    // Required for create operations
	IP           string           `json:"ip"`                      // Required for create operations
	DNS          string           `json:"dns"`                     // Required for create operations
	Port         string           `json:"port"`                    // Required for create operations
	UseIP        UseIPOption      `json:"useip"`                   // Required for create operations
	Main         MainInterface    `json:"main"`                    // Required for create operations
	Available    InterfaceState   `json:"available,omitempty"`     // Read-only
	DisableUntil int64            `json:"disable_until,omitempty"` // Read-only; timestamp
	Error        string           `json:"error,omitempty"`         // Read-only
	ErrorsFrom   int64            `json:"errors_from,omitempty"`   // Read-only; timestamp
	Details      InterfaceDetails `json:"details,omitempty"`       // Required if Type is SNMP

	// Returned by hostinterface.get when the matching Select* parameter is set (read-only)
	Hosts []Host `json:"hosts,omitempty"` // SelectHosts: the host the interface belongs to
	Items []Item `json:"items,omitempty"` // SelectItems

	// Counts of related objects, filled when the select parameter named in the comment is
	// SelectCount ("count"). Read-only: never sent.
	ItemsCount int `json:"-" count:"items"` // SelectItems
}

// InterfaceDetails represents the details of a host interface, particularly for SNMP.
//
// HostUpdate merges the details of an SNMPv3 interface given with its InterfaceID: a nil field keeps
// its current value. The fields where 0 or "" is a valid value are pointers, so they can be set back,
// e.g. SecurityLevel: new(SecurityLevelNoAuthNoPriv).
type InterfaceDetails struct {
	Version        SNMPVersion    `json:"version"`                   // Required
	Bulk           *BulkSetting   `json:"bulk,omitempty"`            // BulkEnabled or BulkDisabled; nil leaves the server default (enabled)
	Community      string         `json:"community,omitempty"`       // Required if Version is SNMPv1 or SNMPv2c
	MaxRepetitions string         `json:"max_repetitions,omitempty"` // GetBulkRequest max repetitions for SNMPv2c/v3 walk[] items; default "10". User macros need Zabbix 8.0+
	Retries        string         `json:"retries,omitempty"`         // Retries after a request timeout for walk[]/get[] items; default "5". Zabbix 8.0+ (7.x silently drops it); user macros supported
	SecurityName   *string        `json:"securityname,omitempty"`    // SNMPv3 only
	SecurityLevel  *SecurityLevel `json:"securitylevel,omitempty"`   // SNMPv3 only
	AuthPassphrase *string        `json:"authpassphrase,omitempty"`  // SNMPv3 only
	PrivPassphrase *string        `json:"privpassphrase,omitempty"`  // SNMPv3 only
	AuthProtocol   *AuthProtocol  `json:"authprotocol,omitempty"`    // SNMPv3 only
	PrivProtocol   *PrivProtocol  `json:"privprotocol,omitempty"`    // SNMPv3 only
	ContextName    *string        `json:"contextname,omitempty"`     // SNMPv3 only
}

// withoutReadOnly clears the fields only HostInterfaceGet fills, because the server rejects most of them.
func (i HostInterface) withoutReadOnly() HostInterface {
	i.Available, i.DisableUntil, i.Error, i.ErrorsFrom = 0, 0, "", 0
	i.Hosts, i.Items = nil, nil
	return i
}

// interfacesWithoutReadOnly returns interfaces without their read-only fields. A nil list stays nil and
// an empty one stays empty: in HostUpdate they mean "unchanged" and "delete all".
func interfacesWithoutReadOnly(interfaces []HostInterface) []HostInterface {
	interfaces = slices.Clone(interfaces)
	for i := range interfaces {
		interfaces[i] = interfaces[i].withoutReadOnly()
	}
	return interfaces
}

type HostInterfaceGetParams struct {
	GetParams

	HostIDs      []string `json:"hostids,omitempty"`      // string or []string
	InterfaceIDs []string `json:"interfaceids,omitempty"` // string or []string
	ItemIDs      []string `json:"itemids,omitempty"`      // string or []string
	TriggerIDs   []string `json:"triggerids,omitempty"`   // string or []string

	SelectHosts any `json:"selectHosts,omitempty"`
	SelectItems any `json:"selectItems,omitempty"`
}

type HostInterfaceCreateResponse struct {
	HostInterfaceIDs []string `json:"interfaceids"` // IDs of the created HostInterfaces
}

type HostInterfaceDeleteResponse struct {
	HostInterfaceIDs []string `json:"interfaceids"` // IDs of the deleted HostInterfaces
}

type HostInterfaceUpdateResponse struct {
	HostInterfaceIDs []string `json:"interfaceids"` // IDs of the updated HostInterface
}

func (z *zabbixClient) HostInterfaceGet(ctx context.Context, params HostInterfaceGetParams) ([]HostInterface, error) {

	var result []HostInterface

	err := z.makeRequest(ctx, "hostinterface.get", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// HostInterfaceCount returns the number of host interfaces HostInterfaceGet would return for params
// (hostinterface.get with countOutput).
func (z *zabbixClient) HostInterfaceCount(ctx context.Context, params HostInterfaceGetParams) (int, error) {
	return z.count(ctx, "hostinterface.get", params)
}

// HostInterfaceCreate calls hostinterface.create.
//
// Deprecated: hostinterface.create was removed in Zabbix 8.0, where this returns
// ErrMethodRemoved. Use HostMassAdd with Interfaces, which works on every version.
func (z *zabbixClient) HostInterfaceCreate(ctx context.Context, params HostInterface) (*HostInterfaceCreateResponse, error) {
	if err := z.removedIn("hostinterface.create", 8, 0, "use HostMassAdd with Interfaces"); err != nil {
		return nil, err
	}

	var result HostInterfaceCreateResponse

	err := z.makeRequest(ctx, "hostinterface.create", params.withoutReadOnly(), &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// HostInterfaceUpdate calls hostinterface.update.
//
// Deprecated: hostinterface.update was removed in Zabbix 8.0, where this returns
// ErrMethodRemoved. Use HostUpdate with the host's full interface list, which works on
// every version: interfaces given with their InterfaceID are updated in place, and
// interfaces left out are deleted.
func (z *zabbixClient) HostInterfaceUpdate(ctx context.Context, params HostInterface) (*HostInterfaceUpdateResponse, error) {
	if err := z.removedIn("hostinterface.update", 8, 0, "use HostUpdate with the host's full interface list"); err != nil {
		return nil, err
	}

	var result HostInterfaceUpdateResponse

	err := z.makeRequest(ctx, "hostinterface.update", params.withoutReadOnly(), &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// HostInterfaceDelete calls hostinterface.delete.
//
// Deprecated: hostinterface.delete was removed in Zabbix 8.0, where this returns
// ErrMethodRemoved. Use HostUpdate with only the interfaces to keep, which works on
// every version.
func (z *zabbixClient) HostInterfaceDelete(ctx context.Context, params []string) (*HostInterfaceDeleteResponse, error) {
	if err := z.removedIn("hostinterface.delete", 8, 0, "use HostUpdate with only the interfaces to keep"); err != nil {
		return nil, err
	}

	var result HostInterfaceDeleteResponse

	err := z.makeRequest(ctx, "hostinterface.delete", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
