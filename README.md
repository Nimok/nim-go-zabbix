# nim-go-zabbix

## Overview

Go package that enables easy integration with the Zabbix API, for Zabbix 7.0 to 8.0.
Made to be useful in both long-running applications and scripts.

## Install

```
go get github.com/nimok/nim-go-zabbix
```

Requires Go 1.26 or later.

## Quickstart

```go
package main

import (
	"context"
	"log"

	zabbix "github.com/nimok/nim-go-zabbix"
)

func main() {
	// Create context for usage in requests
	ctx := context.Background()

	// Create client with username/password as authentication method
	client, err := zabbix.NewClient("http://<your-zabbix-server>/api_jsonrpc.php",
		zabbix.WithUserPass("bestUsername", "excellentPassword"))
	if err != nil {
		log.Fatal(err)
	}

	// Login
	err = client.Authenticate(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Get hosts with a filter
	hosts, err := client.HostGet(ctx, zabbix.HostGetParams{
		GetParams: zabbix.GetParams{
			Filter: map[string]any{"host": "Zabbix server"},
			Output: zabbix.SelectExtendedOutput,
		},
	})
	if err != nil {
		log.Println(err)
	}

	// Do something with your host/hosts
	for _, host := range hosts {
		log.Println(host.HostID)
	}

	// End the session
	err = client.Logout(ctx)
	if err != nil {
		log.Println(err)
	}
}
```

## Features

Supports different authentication methods using functional options on the client.
Example:

```go
// Create client with username/password as authentication method
client, err := zabbix.NewClient("http://<your-zabbix-server>/api_jsonrpc.php",
    zabbix.WithUserPass("bestUsername", "excellentPassword"))
if err != nil {
    log.Fatal(err)
}
```

```go
// Create client with an api token
client, err := zabbix.NewClient("http://<your-zabbix-server>/api_jsonrpc.php",
    zabbix.WithAPIToken("someapitoken"))
if err != nil {
    log.Fatal(err)
}
```

Call `Authenticate` with either method before other calls. With an API token it returns an error if the token doesn't
exist, is disabled or has expired. `Logout` does nothing with an API token, since there is no session to end.

Keeps a login session alive in a long-running application by refreshing it at an interval. The refresher logs in
again if the session has ended. With an API token it checks the token instead.

```go
client, err := zabbix.NewClient("http://<your-zabbix-server>/api_jsonrpc.php",
    zabbix.WithUserPass("bestUsername", "excellentPassword"))
if err != nil {
    log.Fatal(err)
}

// Login
err = client.Authenticate(ctx)
if err != nil {
    log.Fatal(err)
}

err = client.StartTokenRefresher(time.Minute * 10) // Refresh the session every 10 minutes
if err != nil {
    log.Fatal(err)
}
defer client.StopTokenRefresher()
```

Use a custom callback for errors from the token refresher:

```go
client, err := zabbix.NewClient("http://<your-zabbix-server>/api_jsonrpc.php",
    zabbix.WithUserPass("bestUsername", "excellentPassword"),
    zabbix.WithErrorCallback(func(err error) { // Setup custom error handling
        // Do what you want with the errors
        log.Println(err)
    }),
)
```

Every method that calls the server takes a context, so you can cancel it or give it a deadline. A request also times
out after `zabbix.DefaultTimeout` (60 seconds). For another timeout, a proxy or custom TLS settings, pass your own
HTTP client. Set its `Timeout` too: a client without one never times out.

```go
client, err := zabbix.NewClient("http://<your-zabbix-server>/api_jsonrpc.php",
    zabbix.WithAPIToken("someapitoken"),
    zabbix.WithHTTPClient(&http.Client{Timeout: 5 * time.Minute}),
)
```

Returns errors from the Zabbix API as `*zabbix.APIError`, with the code, message and details:

```go
_, err := client.HostUpdate(ctx, []zabbix.Host{{HostID: "10084", Name: "New name"}})
var apiErr *zabbix.APIError
if errors.As(err, &apiErr) {
    log.Println(apiErr.Code, apiErr.Data)
}
```

When a login session has ended on the server, calls fail with an error that matches `zabbix.ErrSessionTerminated`. The
client doesn't log in again by itself, unless the token refresher is running; call `Authenticate` to do so:

```go
hosts, err := client.HostGet(ctx, params)
if errors.Is(err, zabbix.ErrSessionTerminated) {
    if err := client.Authenticate(ctx); err != nil {
        return err
    }
    hosts, err = client.HostGet(ctx, params)
}
```

Detects the Zabbix server version when authenticating, so you can branch on it:

```go
if err := client.Authenticate(ctx); err != nil {
    log.Fatal(err)
}

v := client.ServerVersion() // e.g. zabbix.Version{Major: 8, Minor: 0, Patch: 1}
if v.AtLeast(8, 0) {
    // Zabbix 8.0 or newer
}
```

`Authenticate` calls `apiinfo.version` (no credentials needed) before logging in, and fails if the
version can't be read. The token refresher re-detects it, so a long-running client follows a server upgrade.

Counts objects without fetching them: every Get method has a Count method that takes the same parameters
(the API's `countOutput`).

```go
n, err := client.ItemCount(ctx, zabbix.ItemGetParams{HostIDs: []string{"10084"}})
```

A select parameter set to `zabbix.SelectCount` returns the number of related objects in the result's count
field instead, e.g. `SelectInterfaces: zabbix.SelectCount` fills `Host.InterfacesCount`. The server only supports it for
relations that have such a field.

## Setting and updating fields

Optional fields where the zero value is meaningful (e.g. `Item.Type`) are pointers. Set them with the built-in
`new`, e.g. `zabbix.Item{Type: new(zabbix.ItemTypeZabbixAgent)}`.

Many fields with a fixed set of values have their own type and constants, e.g. `zabbix.SeverityHigh` for
`Problem.Severity`. Combine the constants of a bitmask with `|`, e.g. `TLSAccept: zabbix.TLSPSK | zabbix.TLSCert`.

Create and update methods take a list and send it in one request. If the server rejects one object, it creates or changes
none of them. The returned IDs are in the order of the list.

Update methods leave unset fields unchanged. To clear a text field, set it to `new("")`; to clear a list, set it to an
empty list (a `nil` list is unset). The server rejects an empty list where at least one entry is required, e.g.
`Host.Groups` and `Maintenance.TimePeriods`.

```go
_, err := client.ItemUpdate(ctx, []zabbix.Item{{
    ItemID:        "51066",
    Description:   new(""),                          // clear
    RequestMethod: new(zabbix.ItemRequestMethodGET), // set back to 0
    Tags:          []zabbix.Tag{},                   // remove all tags
}})
```

The safest update is a new object with only the ID and the fields to change, as above. An object from a Get method can
also be passed back, with these limits:

- Get methods return empty lists as non-nil, so an update sends them too. Set the lists you don't mean to change to
  `nil`.
- `HostGet` returns the linked templates and host groups in `ParentTemplates` and `HostGroups`, while create and update
  take them in `Templates` and `Groups`. So `HostUpdate` leaves those of a fetched host alone, even if you change
  `ParentTemplates` or `HostGroups`. To change them, set `Templates` or `Groups` to the complete new list: it replaces
  the current one. `HostMassAdd` adds to it instead.
- An `InterfaceID` is only valid on the host it came from. Clear it to copy an interface to another existing host.
- Of a host created by low-level discovery, the server only lets `HostUpdate` change `Status`, `Description`, `Tags`,
  `Macros`, `Inventory` and `Templates`. It rejects any other field, even an unchanged one.
- `ItemUpdate` leaves out the fields the server never accepts, such as `HostID` and `LastValue`. For an item inherited
  from a template (`TemplateID` isn't `"0"`) or discovered by low-level discovery (`Flags` is
  `zabbix.ObjectOriginDiscovered`), pass only `ItemID` and the fields to change: the server rejects the fields that come
  from the template or the item prototype, even with an unchanged value.
- `MaintenanceGet` returns host groups in `HostGroups`, and with their names in `ReturnedHostGroups`. Change `HostGroups`:
  `MaintenanceUpdate` and `MaintenanceCreate` ignore the other one.
- Fetch the time periods, tags and event names of a maintenance with `zabbix.SelectExtendedOutput` if you pass them back.
  The server fills in defaults for missing fields, e.g. a period without its type becomes a one-time one.

To copy an item, fetch it with `Output`, `SelectTags` and `SelectPreprocessing` set to `zabbix.SelectExtendedOutput`:
what isn't fetched is missing from the copy. Clear its `ItemID` and `UUID` and pass it to `ItemCreate`:

- On the same host, set a new `Key` and clear `InventoryLink`. For an item inherited from a template, also clear
  `ValueMapID` or set it to a value map of the host.
- On another host, set `HostID` and that host's own `InterfaceID`, `MasterItemID` and `ValueMapID`.

To copy a host, fetch it with the selects for everything the copy needs, set `Templates` to `ParentTemplates` and `Groups`
to `HostGroups`, and pass it to `HostCreate` with a new `Host` and `Name`. Set the values of secret macros and the PSK
again. The copy doesn't have the value maps, items, triggers, graphs and web scenarios of the host itself, nor inventory
properties that `Inventory` has no field for.

To change one macro of a host, get the host with `SelectMacros: zabbix.SelectExtendedOutput`, change that macro and pass the
full list to `HostUpdate`; macros left out are deleted. The server never returns the value of a secret macro, so its
`Value` is `nil`. The secret is kept if you leave the macro's `HostMacroID` and `Type` as they are. If you change the
`Type`, set a new `Value` too: changing it to text without one erases the secret, without an error.

A `HostMacroID` is only valid on the host it came from. To copy macros to another existing host, clear it and give
secret macros a `Value`.

## Supported API methods

| Zabbix API | Client methods |
|---|---|
| `apiinfo` | `APIInfoVersion` |
| `history` | `HistoryGet`, `HistoryCount`, `HistoryClear`, `HistoryPush` |
| `host` | `HostGet`, `HostCount`, `HostCreate`, `HostUpdate`, `HostDelete`, `HostMassAdd` |
| `hostgroup` | `HostGroupGet`, `HostGroupCount` |
| `hostinterface` | `HostInterfaceGet`, `HostInterfaceCount`; before Zabbix 8.0 also `HostInterfaceCreate`, `HostInterfaceUpdate`, `HostInterfaceDelete` |
| `item` | `ItemGet`, `ItemCount`, `ItemCreate`, `ItemUpdate`, `ItemDelete` |
| `maintenance` | `MaintenanceGet`, `MaintenanceCount`, `MaintenanceCreate`, `MaintenanceUpdate`, `MaintenanceDelete` |
| `problem` | `ProblemGet`, `ProblemCount` |
| `proxy` | `ProxyGet`, `ProxyCount`, `ProxyCreate`, `ProxyDelete` |
| `template` | `TemplateGet`, `TemplateCount` |
| `token` | `TokenCreate`, `TokenGenerate`, `TokenDelete` |
| `trend` | `TrendGet`, `TrendCount` |
| `user` | `Authenticate`, `Logout` |

## Supported Zabbix versions

CI runs the integration tests against Zabbix 7.0, 7.2, 7.4 and 8.0.

Zabbix 8.0 removed the `hostinterface` write methods, so `HostInterfaceCreate`, `HostInterfaceUpdate` and
`HostInterfaceDelete` return `zabbix.ErrMethodRemoved` there. Manage interfaces through the host instead; this works
on every supported version:

- add: `HostMassAdd` with `Interfaces`
- change or remove: `HostUpdate` with the host's full interface list (from `HostInterfaceGet`). Interfaces given
  with their `InterfaceID` are updated in place; interfaces left out are deleted.

Zabbix 8.0 turns API access (`api.access`) off by default for user roles. On a new install that covers every role
except Super admin, including the built-in User and Admin roles. On an upgraded install it covers only roles created
after the upgrade. A user with such a role can still log in, but every call then fails with
`No permissions to call "host.get"` (or whichever method was called). Turn on "Access to API" in the user's role
(Users → User roles), or set the role's `rules.api.access` to 1 through `role.update`. Also new in 8.0: an API
"Allow list" with no methods denies every method; before 8.0 it allowed all of them.

## Upgrading

[CHANGELOG.md](CHANGELOG.md) lists the changes in each release and how to migrate from v0.0.7.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to run the tests.

## License

nim-go-zabbix is released under the [MIT License](LICENSE).
