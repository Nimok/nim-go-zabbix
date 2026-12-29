package zabbix

// ItemType represents the item type (`type`).
type ItemType int

const (
	ItemTypeZabbixAgent       ItemType = 0
	ItemTypeTrapper           ItemType = 2
	ItemTypeSimpleCheck       ItemType = 3
	ItemTypeInternal          ItemType = 5
	ItemTypeZabbixAgentActive ItemType = 7
	ItemTypeWebItem           ItemType = 9 // read-only; created by web scenarios
	ItemTypeExternalCheck     ItemType = 10
	ItemTypeDatabaseMonitor   ItemType = 11
	ItemTypeIPMIAgent         ItemType = 12
	ItemTypeSSHAgent          ItemType = 13
	ItemTypeTelnetAgent       ItemType = 14
	ItemTypeCalculated        ItemType = 15
	ItemTypeJMXAgent          ItemType = 16
	ItemTypeSNMPTrap          ItemType = 17
	ItemTypeDependent         ItemType = 18
	ItemTypeHTTPAgent         ItemType = 19
	ItemTypeSNMPAgent         ItemType = 20
	ItemTypeScript            ItemType = 21
	ItemTypeBrowser           ItemType = 22
	ItemTypeTelemetryQuery    ItemType = 24 // Zabbix 8.0+; configure with Item.Query
)

// ItemValueType represents the type of information of the item (`value_type`).
type ItemValueType int

const (
	ItemValueTypeFloat    ItemValueType = 0
	ItemValueTypeChar     ItemValueType = 1
	ItemValueTypeLog      ItemValueType = 2
	ItemValueTypeUnsigned ItemValueType = 3
	ItemValueTypeText     ItemValueType = 4
	ItemValueTypeBinary   ItemValueType = 5
	ItemValueTypeJSON     ItemValueType = 6 // Zabbix 8.0+
)

// ItemStatus represents whether the item is enabled (`status`).
type ItemStatus int

const (
	ItemStatusEnabled  ItemStatus = 0
	ItemStatusDisabled ItemStatus = 1
)

// ItemState is whether the item can be collected (`state`, read-only).
type ItemState int

const (
	ItemStateNormal       ItemState = 0
	ItemStateNotSupported ItemState = 1
)

// ItemRequestMethod is the request method of an HTTP agent item (`request_method`).
type ItemRequestMethod int

const (
	ItemRequestMethodGET  ItemRequestMethod = 0
	ItemRequestMethodPOST ItemRequestMethod = 1
	ItemRequestMethodPUT  ItemRequestMethod = 2
	ItemRequestMethodHEAD ItemRequestMethod = 3
)

// ItemPostType is the type of the request body of an HTTP agent item (`post_type`).
type ItemPostType int

const (
	ItemPostTypeRaw  ItemPostType = 0
	ItemPostTypeJSON ItemPostType = 2
	ItemPostTypeXML  ItemPostType = 3
)

// ItemRetrieveMode is which part of the response an HTTP agent item stores (`retrieve_mode`).
type ItemRetrieveMode int

const (
	ItemRetrieveModeBody    ItemRetrieveMode = 0
	ItemRetrieveModeHeaders ItemRetrieveMode = 1 // the only mode for ItemRequestMethodHEAD
	ItemRetrieveModeBoth    ItemRetrieveMode = 2
)

// ItemOutputFormat is how an HTTP agent item stores the response (`output_format`).
type ItemOutputFormat int

const (
	ItemOutputFormatRaw  ItemOutputFormat = 0
	ItemOutputFormatJSON ItemOutputFormat = 1 // converted to JSON
)

// ItemAuthType is the authentication method of an item (`authtype`). The values depend on the item type:
// use the ItemHTTPAuth constants for ItemTypeHTTPAgent and the ItemSSHAuth ones for ItemTypeSSHAgent.
type ItemAuthType int

// Authentication methods of HTTP agent items.
const (
	ItemHTTPAuthNone     ItemAuthType = 0
	ItemHTTPAuthBasic    ItemAuthType = 1
	ItemHTTPAuthNTLM     ItemAuthType = 2
	ItemHTTPAuthKerberos ItemAuthType = 3
	ItemHTTPAuthDigest   ItemAuthType = 4
)

// Authentication methods of SSH agent items.
const (
	ItemSSHAuthPassword  ItemAuthType = 0
	ItemSSHAuthPublicKey ItemAuthType = 1
)

// ItemPreprocessingType represents the preprocessing step type (`type`).
type ItemPreprocessingType int

const (
	ItemPreprocessingCustomMultiplier          ItemPreprocessingType = 1
	ItemPreprocessingRightTrim                 ItemPreprocessingType = 2
	ItemPreprocessingLeftTrim                  ItemPreprocessingType = 3
	ItemPreprocessingTrim                      ItemPreprocessingType = 4
	ItemPreprocessingRegex                     ItemPreprocessingType = 5
	ItemPreprocessingBoolToDecimal             ItemPreprocessingType = 6
	ItemPreprocessingOctalToDecimal            ItemPreprocessingType = 7
	ItemPreprocessingHexToDecimal              ItemPreprocessingType = 8
	ItemPreprocessingSimpleChange              ItemPreprocessingType = 9
	ItemPreprocessingChangePerSecond           ItemPreprocessingType = 10
	ItemPreprocessingXMLXPath                  ItemPreprocessingType = 11
	ItemPreprocessingJSONPath                  ItemPreprocessingType = 12
	ItemPreprocessingInRange                   ItemPreprocessingType = 13
	ItemPreprocessingMatchesRegex              ItemPreprocessingType = 14
	ItemPreprocessingNotMatchesRegex           ItemPreprocessingType = 15
	ItemPreprocessingCheckJSONError            ItemPreprocessingType = 16
	ItemPreprocessingCheckXMLError             ItemPreprocessingType = 17
	ItemPreprocessingCheckRegexError           ItemPreprocessingType = 18
	ItemPreprocessingDiscardUnchanged          ItemPreprocessingType = 19
	ItemPreprocessingDiscardUnchangedHeartbeat ItemPreprocessingType = 20
	ItemPreprocessingJavaScript                ItemPreprocessingType = 21
	ItemPreprocessingPrometheusPattern         ItemPreprocessingType = 22
	ItemPreprocessingPrometheusToJSON          ItemPreprocessingType = 23
	ItemPreprocessingCSVToJSON                 ItemPreprocessingType = 24
	ItemPreprocessingReplace                   ItemPreprocessingType = 25
	ItemPreprocessingCheckUnsupported          ItemPreprocessingType = 26
	ItemPreprocessingXMLToJSON                 ItemPreprocessingType = 27
	ItemPreprocessingSNMPWalkValue             ItemPreprocessingType = 28
	ItemPreprocessingSNMPWalkToJSON            ItemPreprocessingType = 29
	ItemPreprocessingSNMPGetValue              ItemPreprocessingType = 30
)

// ItemPreprocessingErrorHandler represents the action taken when a preprocessing step fails (`error_handler`).
type ItemPreprocessingErrorHandler int

const (
	ItemPreprocessingErrorDefault  ItemPreprocessingErrorHandler = 0 // set item state to "not supported"
	ItemPreprocessingErrorDiscard  ItemPreprocessingErrorHandler = 1
	ItemPreprocessingErrorSetValue ItemPreprocessingErrorHandler = 2
	ItemPreprocessingErrorSetError ItemPreprocessingErrorHandler = 3
)

// ItemOption turns an option of an HTTP agent item on or off (`allow_traps`, `follow_redirects`,
// `verify_host`, `verify_peer`).
type ItemOption int

const (
	ItemOptionOff ItemOption = 0
	ItemOptionOn  ItemOption = 1
)

// ItemValueMapMappingType is how a value map mapping compares a value (`type`).
type ItemValueMapMappingType int

const (
	ItemValueMapMappingEquals         ItemValueMapMappingType = 0
	ItemValueMapMappingGreaterOrEqual ItemValueMapMappingType = 1
	ItemValueMapMappingLessOrEqual    ItemValueMapMappingType = 2
	ItemValueMapMappingInRange        ItemValueMapMappingType = 3 // e.g. "1-10,20"
	ItemValueMapMappingRegexp         ItemValueMapMappingType = 4
	ItemValueMapMappingDefault        ItemValueMapMappingType = 5 // when no other mapping matches; has no Value
)
