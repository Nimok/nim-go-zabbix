# Changelog

## v0.1.0

What the library already covered now works correctly on Zabbix 7.0 to 8.0, and the known breaking changes are done.
Upgrading from v0.0.7 needs code changes: see [Migrating from v0.0.7](#migrating-from-v007).

### New

- **Zabbix 8.0**, including its new fields, telemetry query items and the JSON value type. CI tests 7.0, 7.2, 7.4 and
  8.0.
- **Lists:** create and update methods take a list and send it in one request. If the server rejects one object, it
  creates or changes none of them. Only the deprecated `HostInterface` methods still take one object.
- **Typed constants** for fields with a fixed set of values, e.g. `zabbix.SeverityHigh`.
- **Clearing fields:** an update can set a field back to 0, clear a text and empty a list.
- **Passing objects back:** items, hosts and maintenances from a Get method can be passed to update and create. The
  documentation of each type lists the limits.
- **Count methods** next to every Get method, and `zabbix.SelectCount` for related objects.
- **Select results:** every select parameter has a field for its result, e.g. `Host.ParentTemplates` and `Template.Items`.
- **Errors:** server errors are `*zabbix.APIError`. `zabbix.ErrSessionTerminated` matches a session that has ended.
- **Client:** `Authenticate` takes a context, `WithHTTPClient` sets your own HTTP client, and `ServerVersion` returns the
  version of the server.
- **Token refresher:** can be stopped and started again, and keeps the session instead of opening a new one each time.

### Fixed

- Updates left out fields set to 0 and empty lists, without an error.
- `HostUpdate` with a host from `HostGet` erased the values of secret macros.
- `Authenticate` accepted an API token that doesn't exist, and `Logout` returned an error for clients with an API token.
- `Authenticate` had no timeout.
- `HostCreate` and `HostUpdate` sent read-only fields, which Zabbix can store. A copy of a discovered host was marked as
  discovered itself.

### Migrating from v0.0.7

Requires Go 1.26. Most changes give a compile error. Read
[Changes without a compile error](#changes-without-a-compile-error) for the others.

#### 1. Rename

These commands do most of the renames (GNU sed; on macOS use `gsed`). Commit first, and check the diff: they also change
your own names that are spelled the same.

```
find . -name '*.go' -exec sed -i -E \
  -e 's/\bzabbix\.Ptr\(/new(/g; s/\bzabbix\.ProblemTag\b/zabbix.Tag/g' \
  -e 's/\bzabbix\.HistoryPushParams\b/[]zabbix.HistoryPushValue/g' \
  -e 's/\b(Get|HostGet|HostGroupGet|ProxyGet|TemplateGet)Parameters\b/\1Params/g' \
  -e 's/\bGetParametersSortOrder(ASC|DESC)\b/SortOrder\1/g' \
  -e 's/\bSortfield\b/SortField/g; s/\bSortorder\b/SortOrder/g' \
  -e 's/\bHostgroupGet\b/HostGroupGet/g' \
  -e 's/\bTls(Connect|Accept|Issuer|Subject|PSK|PSKIdentity)\b/TLS\1/g' \
  -e 's/\bTLSPsk(Identity)?\b/TLSPSK\1/g' \
  -e 's/\bTimeoutHttpAgent\b/TimeoutHTTPAgent/g; s/\bTimeoutSnmpAgent\b/TimeoutSNMPAgent/g' \
  -e 's/\bTimeoutSshAgent\b/TimeoutSSHAgent/g; s/\bTimeoutDbMonitor\b/TimeoutDBMonitor/g' \
  -e 's/\b(Select|With|WithMonitored)HttpTests\b/\1HTTPTests/g; s/\bHttpTestIDs\b/HTTPTestIDs/g' \
  -e 's/\bIPMIAuthtype\b/IPMIAuthType/g; s/\bMacAddress(A|B)\b/MACAddress\1/g' \
  -e 's/\bSelectTimeperiods\b/SelectTimePeriods/g; s/\bActionUser\b/ActionUserIDs/g' \
  -e 's/\b(Problem|Item)GetTag\b/TagFilter/g; s/\bItemValueMap(Mapping)?\b/ValueMap\1/g' \
  -e 's/\bMaintenance(WithData|NoData)\b/MaintenanceType\1/g' \
  -e 's/\bMaintenance(None|Active)\b/HostMaintenanceStatus\1/g' \
  -e 's/\bSNMPSecurity(NoAuthNoPriv|AuthNoPriv|AuthPriv)\b/SecurityLevel\1/g' \
  {} +
gofmt -w .
```

Two changes are left to do by hand: `TokenGenerateResponse.TokenId` is now `TokenID`, and calls with an explicit type,
such as `zabbix.Ptr[int](5)`, become `new(5)`.

#### 2. Change the method calls

| v0.0.7 | v0.1.0 |
|---|---|
| `client.Authenticate()` | `client.Authenticate(ctx)` |
| `ok, err := client.Logout(ctx)` | `err := client.Logout(ctx)` |
| `HostUpdate(ctx, host)` | `HostUpdate(ctx, []zabbix.Host{host})` |
| `ItemCreate(ctx, zabbix.ItemCreateParams{Item: item})`, and `ItemUpdate` in the same way | `ItemCreate(ctx, []zabbix.Item{item})` |
| `MaintenanceCreate(ctx, zabbix.MaintenanceCreateParams{Maintenance: m})`, and `MaintenanceUpdate` in the same way | `MaintenanceCreate(ctx, []zabbix.Maintenance{m})` |
| `ProxyCreate(ctx, zabbix.ProxyCreateParameters{Proxy: proxy, Hosts: hosts})` | `ProxyCreate(ctx, []zabbix.Proxy{proxy})`, with the hosts in `proxy.Hosts` |
| `TokenCreate(ctx, token)` | `TokenCreate(ctx, []zabbix.Token{token})` |
| `ItemDelete(ctx, zabbix.ItemDeleteParams{id})`, and `MaintenanceDelete`, `TokenDelete`, `TokenGenerate` and `HistoryClear` in the same way | `ItemDelete(ctx, []string{id})` |
| `ProblemGet` and `MaintenanceGet` return `*[]T` | they return `[]T`: remove the `*` |

Your own implementations of `zabbix.Client`, such as mocks, need the new signatures and methods.

#### 3. Change the field types

**Pointers.** A field is a pointer if 0 or an empty text is a valid value. Set it with `new(...)`; it's `nil` if the
server didn't return it.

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
`SuppressUntil` in `ProblemAcknowledge` and `ProblemSuppressionRef`. Remove your own parsing, e.g. use
`time.Unix(history.Clock, 0)`.

**Typed constants.** Fields with a fixed set of values have their own type instead of `int` or `string`, and so do the
constants. Code that sets a field with its constants still compiles, apart from the pointers above. A number in a variable or
inside `new(...)` needs the constant or a conversion, e.g. `new(zabbix.HostStatusMonitored)` or `zabbix.HostStatus(n)`.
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

#### 4. Replace what was removed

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
| `AuthRequest`, `LogoutSuccess` | nothing |

#### Changes without a compile error

- **The groups of a fetched host are in `Host.HostGroups`.** `Host.Groups` still exists, but only for create and update:
  `HostGet` leaves it empty. `Groups: append(host.Groups, group)` still compiles, but then **removes the host from all its
  other groups**. Use `append(host.HostGroups, group)`, or `HostMassAdd` to only add a group.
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
- **Encoding results to JSON yourself:** `History`, `Trend`, `Problem`, `ProblemAcknowledge` and `ProblemSuppressionRef`
  have numbers and booleans where they had strings. The tags of a problem leave out an empty `value`.
  `InterfaceDetails.MaxRepetitions` has a string where it had a number. JSON of these types that you stored with v0.0.7
  can't be decoded any more.
- **Templates** (`text/template`) that compare such a field with a text, e.g. `{{if eq .Severity "4"}}`, fail when they
  run.
- **Comparing `Macro`, `Token`, `Inventory`, `InterfaceDetails` or `MaintenanceProblemTag` values** with `==` or
  `slices.Contains`, or using them as map keys, compares pointers. Two values with the same content aren't equal.
