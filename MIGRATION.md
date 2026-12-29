# Migrating from v0.0.7 to v0.1.0

Requires Go 1.26. Most changes give a compile error. Read
[Changes without a compile error](#changes-without-a-compile-error) for the others.

## 1. Rename

**Types**

| v0.0.7 | v0.1.0 |
|---|---|
| `GetParameters` | `GetParams` |
| `HostGetParameters` | `HostGetParams` |
| `HostGroupGetParameters` | `HostGroupGetParams` |
| `ProxyGetParameters` | `ProxyGetParams` |
| `TemplateGetParameters` | `TemplateGetParams` |
| `ProblemGetTag`, `ItemGetTag` | `TagFilter` |
| `ProblemTag` | `Tag` |
| `ItemValueMap` | `ValueMap` |
| `ItemValueMapMapping` | `ValueMapMapping` |

**Methods and functions**

| v0.0.7 | v0.1.0 |
|---|---|
| `HostgroupGet` | `HostGroupGet` |
| `zabbix.Ptr(x)` | `new(x)`, which is built into Go |

**Fields**

| Type in v0.1.0 | v0.0.7 | v0.1.0 |
|---|---|---|
| `GetParams` | `Sortfield`, `Sortorder` | `SortField`, `SortOrder` |
| `Host` | `TlsConnect`, `TlsAccept` | `TLSConnect`, `TLSAccept` |
| `Host` | `TlsIssuer`, `TlsSubject` | `TLSIssuer`, `TLSSubject` |
| `Host` | `TlsPSK`, `TlsPSKIdentity` | `TLSPSK`, `TLSPSKIdentity` |
| `Host` | `IPMIAuthtype` | `IPMIAuthType` |
| `HostGetParams` | `HttpTestIDs`, `SelectHttpTests` | `HTTPTestIDs`, `SelectHTTPTests` |
| `HostGetParams` | `WithHttpTests`, `WithMonitoredHttpTests` | `WithHTTPTests`, `WithMonitoredHTTPTests` |
| `Inventory` | `MacAddressA`, `MacAddressB` | `MACAddressA`, `MACAddressB` |
| `MaintenanceGetParams` | `SelectTimeperiods` | `SelectTimePeriods` |
| `ProblemGetParams` | `ActionUser` | `ActionUserIDs` |
| `Proxy` | `TLSPsk`, `TLSPskIdentity` | `TLSPSK`, `TLSPSKIdentity` |
| `Proxy` | `TimeoutHttpAgent`, `TimeoutSnmpAgent` | `TimeoutHTTPAgent`, `TimeoutSNMPAgent` |
| `Proxy` | `TimeoutSshAgent`, `TimeoutDbMonitor` | `TimeoutSSHAgent`, `TimeoutDBMonitor` |
| `TemplateGetParams` | `SelectHttpTests` | `SelectHTTPTests` |
| `TokenGenerateResponse` | `TokenId` | `TokenID` |

**Constants**

| v0.0.7 | v0.1.0 |
|---|---|
| `GetParametersSortOrderASC`, `GetParametersSortOrderDESC` | `SortOrderASC`, `SortOrderDESC` |
| `MaintenanceWithData`, `MaintenanceNoData` | `MaintenanceTypeWithData`, `MaintenanceTypeNoData` |
| `MaintenanceNone`, `MaintenanceActive` | `HostMaintenanceStatusNone`, `HostMaintenanceStatusActive` |
| `SNMPSecurityNoAuthNoPriv` | `SecurityLevelNoAuthNoPriv` |
| `SNMPSecurityAuthNoPriv` | `SecurityLevelAuthNoPriv` |
| `SNMPSecurityAuthPriv` | `SecurityLevelAuthPriv` |

## 2. Change the method calls

| v0.0.7 | v0.1.0 |
|---|---|
| `client.Authenticate()` | `client.Authenticate(ctx)` |
| `ok, err := client.Logout(ctx)` | `err := client.Logout(ctx)` |
| `HostUpdate(ctx, host)` | `HostUpdate(ctx, []zabbix.Host{host})` |
| `ItemCreate(ctx, zabbix.ItemCreateParams{Item: item})`, and `ItemUpdate` with `ItemUpdateParams` | `ItemCreate(ctx, []zabbix.Item{item})` |
| `MaintenanceCreate(ctx, zabbix.MaintenanceCreateParams{Maintenance: m})`, and `MaintenanceUpdate` with `MaintenanceUpdateParams` | `MaintenanceCreate(ctx, []zabbix.Maintenance{m})` |
| `ProxyCreate(ctx, zabbix.ProxyCreateParameters{Proxy: proxy, Hosts: hosts})` | `ProxyCreate(ctx, []zabbix.Proxy{proxy})`, with the hosts in `proxy.Hosts` |
| `TokenCreate(ctx, token)` | `TokenCreate(ctx, []zabbix.Token{token})` |
| `ItemDelete(ctx, zabbix.ItemDeleteParams{id})`; also `MaintenanceDeleteParams`, `TokenDeleteParameters`, `TokenGenerateParameters` and `HistoryClearParams` in their methods | `ItemDelete(ctx, []string{id})` |
| `HistoryPush(ctx, zabbix.HistoryPushParams{value})` | `HistoryPush(ctx, []zabbix.HistoryPushValue{value})` |
| `ProblemGet` and `MaintenanceGet` return `*[]T` | they return `[]T`: remove the `*` |

Your own implementations of `zabbix.Client`, such as mocks, need the new signatures and methods.

## 3. Change the field types

**Pointers.** A field is a pointer if 0 or an empty text is a valid value. Set it with `new(...)`, but leave it `nil` to
keep the current value: `new("")` and `new(0)` [are sent](#changes-without-a-compile-error).

A field is `nil` if the server didn't return it. Check for that before you read it with `*`, or your program can panic.
Common cases are `Macro.Value` of a secret macro and `InterfaceDetails.SecurityName` of an SNMPv2c interface.

| Type | Fields that are now pointers |
|---|---|
| `Host` | `Description`, `InventoryMode`, `IPMIAuthType`, `IPMIUsername`, `IPMIPassword`, `TLSIssuer`, `TLSSubject` |
| `Inventory` | `MACAddressA`, `MACAddressB` |
| `InterfaceDetails` | `Bulk`, `SecurityName`, `SecurityLevel`, `AuthProtocol`, `AuthPassphrase`, `PrivProtocol`, `PrivPassphrase`, `ContextName` |
| `Item` | `AuthType`, `Description`, `HTTPProxy`, `InventoryLink`, `IPMISensor`, `OutputFormat`, `Password`, `PostType`, `Posts`, `RequestMethod`, `RetrieveMode`, `SSLCertFile`, `SSLKeyFile`, `SSLKeyPassword`, `StatusCodes`, `Timeout`, `TrapperHosts`, `Units`, `Username` |
| `Macro` | `Value`, `Description` |
| `Maintenance` | `Description`, `MaintenanceType`, `TagsEvalType` |
| `MaintenanceProblemTag` | `Operator` |
| `Proxy` | `AllowedAddresses`, `CustomTimeouts`, `Description`, `OperatingMode`, `TLSIssuer`, `TLSSubject` |
| `Template` | `Description`, `VendorName`, `VendorVersion` |
| `TemplateGetParams` | `EvalType` |
| `Token` | `ExpiresAt`, `Status` |

`ProblemGetParams.Action` is no longer a pointer.

**Times.** These are now numbers instead of texts, like the other times in the library: `Clock`, `Ns` and `Timestamp` in
`History`, `Clock` in `Trend`, `Clock`, `Ns`, `RClock` and `RNs` in `Problem`, `Clock` in `ProblemAcknowledge`, and
`SuppressUntil` in `ProblemAcknowledge` and `ProblemSuppressionRef`. The count `Num` in `Trend` is a number too. Remove
your own parsing, e.g. use `time.Unix(history.Clock, 0)`.

**Typed constants.** Fields with a fixed set of values have their own type instead of `int` or `string`, and so do the
constants. Code that sets a field with its constants still compiles, apart from the pointers above. A number in a
variable or inside `new(...)` needs the constant or a conversion, e.g. `new(zabbix.HostStatusMonitored)` or
`zabbix.HostStatus(n)`.
These need another change:

| v0.0.7 | v0.1.0 |
|---|---|
| `problem.Severity == "4"`; also `Source`, `Object` and the fields of `ProblemAcknowledge` | `problem.Severity == zabbix.SeverityHigh` |
| `problem.Acknowledged == "1"`, `problem.Suppressed == "1"` | `problem.Acknowledged`, `problem.Suppressed` (`bool`) |
| `history.Severity == "4"` | `history.Severity == zabbix.LogSeverityError` |
| `Item.AllowTraps`, `FollowRedirects`, `VerifyHost`, `VerifyPeer`: `zabbix.Ptr(1)` | `new(zabbix.ItemOptionOn)` |
| `HostInterface.Available == zabbix.AvailabilityAvailable` | `== zabbix.InterfaceStateAvailable` |
| `TemplateGetParameters.Tags: []map[string]string{{"tag": "a"}}` | `Tags: []zabbix.TagFilter{{Tag: "a"}}` |
| `InterfaceDetails.MaxRepetitions: 10` | `MaxRepetitions: "10"` |
| `Operator: zabbix.Ptr(1)` in a tag filter | `Operator: new(zabbix.TagFilterOperatorEquals)` |
| `EvalType: zabbix.Ptr(0)` in `ItemGetParams` and `ProblemGetParams` | `EvalType: new(zabbix.TagEvalTypeAndOr)` |
| `ProblemGetParams`: `Source: zabbix.Ptr(0)`, `Object: zabbix.Ptr(0)` | `new(zabbix.EventSourceTrigger)`, `new(zabbix.EventObjectTrigger)` |
| `ProblemGetParams`: `Severities: []int{4, 5}` | `[]zabbix.Severity{zabbix.SeverityHigh, zabbix.SeverityDisaster}` |

`HostGroup`, `HostInterface`, `Proxy` and `Template` values can't be compared with `==` or `slices.Contains` any more,
because the types have list fields. Compare their IDs.

## 4. Replace what was removed

| Removed | Use instead |
|---|---|
| `GetParameters.CountOutput` | the Count methods, e.g. `HostCount` |
| `GetParameters.PreserveKeys` | nothing; it never returned usable results |
| `SelectHosts`, `SelectItems` and `SelectTriggers` in `GetParameters` | the same field in the parameters of the method, if the method supports it |
| `SortField` in `HostGroupGetParameters`, `ProxyGetParameters` and `TemplateGetParameters` | `GetParams.SortField` |
| `SelectGroups` in `HostGetParameters` | `SelectHostGroups`, and read `Host.HostGroups` instead of `Host.Groups`: see [below](#changes-without-a-compile-error) |
| `SelectGroups` in `MaintenanceGetParams` | `SelectHostGroups` |
| `HostGetParameters.SelectDiscoveryRule`, `HostGroupGetParameters.SelectHostPrototypes`, `ProxyGetParameters.SelectProxyGroup` | nothing; their results were never returned |
| `HostGetParameters`: `ApplicationIDs`, `WithApplications`, `SelectApplications`, `SelectScreens`, `ProxyHosts` | nothing; Zabbix 7.0 doesn't have them |
| `ProblemAcknowledge.EventID` | `Problem.EventID`; the server never returned this field |
| `History.ID` | nothing; the server never returned it |
| `AuthRequest`, `LogoutSuccess` | nothing |

## Changes without a compile error

- **The groups of a fetched host are in `Host.HostGroups`.** `Host.Groups` still exists, but only for create and update:
  `HostGet` leaves it empty. `Groups: append(host.Groups, group)` still compiles, but then **removes the host from all its
  other groups**. Use `append(host.HostGroups, group)`, or `HostMassAdd` to only add a group.
- **Empty texts and zeros are sent.** An update used to leave them out, so the server kept its value. Now
  `Description: new(text)` **clears the description if `text` is empty**, and `new(...)` of 0 sets the field to 0. Leave
  the field `nil` to keep its value. This applies to every field in the pointer table.
- **Reading a pointer that is `nil`** makes your program panic, e.g. `*macro.Value` of a secret macro. These fields used to
  be an empty text or 0.
- **Empty lists are sent.** An update with an empty list that isn't `nil` removes all entries: `HostUpdate` with
  `Interfaces: []zabbix.HostInterface{}` deletes every interface. It used to be ignored. Leave the list `nil` to keep it.
- **Timeout:** a request that takes longer than 60 seconds fails. Set another timeout with `WithHTTPClient`.
- **`Authenticate` with an API token** checks the token on the server. It returns an error if the token doesn't exist, is
  disabled or has expired, and also if the server can't be reached. A session ID passed as an API token is rejected.
- **`Authenticate` calls `apiinfo.version` first.** Fake servers in your tests have to answer it.
- **`StartTokenRefresher`** returns `zabbix.ErrTokenRefresherRunning` if the refresher is already running.
- **`Authenticate` with a password** keeps a session that is still alive. It returns an error if it can't check the
  session.
- **Login errors** have another text: `auth failed: API error: <code> - <message> <details>`. Use `errors.As` with
  `*zabbix.APIError` instead of comparing texts.
- **Macros** from `HostGet` are updated in place. A `HostMacroID` is only valid on its own host, so clear it to copy a
  macro to another existing host. Creating a macro without a `Value` fails; use `new("")` for an empty one.
- **`HostUpdate`** returns an error if an interface belongs to another host. The server would delete the host's own
  interfaces.
- **`HostCreate`, `HostUpdate` and `HostMassAdd`** send only the ID of the groups and templates you pass. Other
  fields are left out, where the server used to return an error. Read-only fields of the host are left out too.
- **`ProxyCreate`** fails without an `OperatingMode`. It used to create an active proxy.
- **`HostInterfaceCreate`, `HostInterfaceUpdate` and `HostInterfaceDelete`** return `zabbix.ErrMethodRemoved` on Zabbix
  8.0, which doesn't have these methods. The README describes what to use instead.
- **Printing or logging a field that is now a pointer** gives its address, e.g. `log.Println(host.Description)`. Check
  where you print the fields in the pointer table. `Problem.Acknowledged` and `Suppressed` print `true` instead of `1`.
- **`%s` with a field that is now a number or `bool`** prints e.g. `%!s(int64=1767000000)`. `go vet` finds these. Use `%v`.
- **Encoding results to JSON yourself:** `History`, `Trend`, `Problem`, `ProblemAcknowledge` and `ProblemSuppressionRef`
  have numbers and booleans where they had strings. The tags of a problem leave out an empty `value`,
  and log entries leave out a `timestamp` or `severity` of 0.
  `InterfaceDetails.MaxRepetitions` has a string where it had a number. JSON of these types that you stored with v0.0.7
  can't be decoded any more.
- **Templates** (`text/template`) that compare such a field with a text, e.g. `{{if eq .Severity "4"}}`, fail when they
  run.
- **Comparing `Macro`, `Token`, `Inventory`, `InterfaceDetails` or `MaintenanceProblemTag` values** with `==` or
  `slices.Contains`, or using them as map keys, compares pointers. Two values with the same content aren't equal.
