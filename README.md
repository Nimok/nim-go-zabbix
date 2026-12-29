# nim-go-zabbix

[![Go Reference](https://pkg.go.dev/badge/github.com/nimok/nim-go-zabbix.svg)](https://pkg.go.dev/github.com/nimok/nim-go-zabbix)
[![Tests](https://github.com/Nimok/nim-go-zabbix/actions/workflows/zabbix.yml/badge.svg?branch=main)](https://github.com/Nimok/nim-go-zabbix/actions/workflows/zabbix.yml?query=branch%3Amain)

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

### Authentication

Use a username and password as above, or an API token:

```go
client, err := zabbix.NewClient(url, zabbix.WithAPIToken("someapitoken"))
```

Call `Authenticate` with either method before other calls. With an API token it returns an error if the token doesn't
exist, is disabled or has expired.

### Long-running applications

The token refresher keeps a login session alive, and logs in again if it has ended:

```go
client, err := zabbix.NewClient(url,
    zabbix.WithUserPass("bestUsername", "excellentPassword"),
    zabbix.WithErrorCallback(func(err error) { log.Println(err) }), // errors from the refresher
)
if err != nil {
    log.Fatal(err)
}
if err := client.Authenticate(ctx); err != nil {
    log.Fatal(err)
}
if err := client.StartTokenRefresher(10 * time.Minute); err != nil {
    log.Fatal(err)
}
defer client.StopTokenRefresher()
```

### Timeouts, proxies and TLS

Every method that calls the server takes a context. A request also times out after 60 seconds. For another timeout, a
proxy or custom TLS settings, pass your own HTTP client. Set its `Timeout` too: a client without one never times out.

```go
client, err := zabbix.NewClient(url,
    zabbix.WithAPIToken("someapitoken"),
    zabbix.WithHTTPClient(&http.Client{Timeout: 5 * time.Minute}),
)
```

### Errors

Errors from the Zabbix API are `*zabbix.APIError`. Without the token refresher, the client doesn't log in again by
itself: once the session has ended, calls fail with an error that matches `zabbix.ErrSessionTerminated`.

```go
hosts, err := client.HostGet(ctx, params)
var apiErr *zabbix.APIError
switch {
case errors.Is(err, zabbix.ErrSessionTerminated):
    // call client.Authenticate and try again
case errors.As(err, &apiErr):
    log.Println(apiErr.Code, apiErr.Message, apiErr.Data)
}
```

### Server version

`Authenticate` also detects the version of the server:

```go
if client.ServerVersion().AtLeast(8, 0) {
    // Zabbix 8.0 or newer
}
```

### Counting

Every Get method has a Count method that takes the same parameters:

```go
n, err := client.ItemCount(ctx, zabbix.ItemGetParams{HostIDs: []string{"10084"}})
```

For the number of related objects, set a select parameter to `zabbix.SelectCount`. E.g.
`SelectInterfaces: zabbix.SelectCount` fills `Host.InterfacesCount`. The server only supports it for relations that have
such a field.

## Creating and updating

Create and update methods take a list and send it in one request. If the server rejects one object, it creates or changes
none of them. The returned IDs are in the order of the list. Only the deprecated `HostInterface` methods take one object.

An update leaves unset fields unchanged:

```go
_, err := client.ItemUpdate(ctx, []zabbix.Item{{
    ItemID:        "51066",
    Description:   new(""),                          // clear
    RequestMethod: new(zabbix.ItemRequestMethodGET), // set back to 0
    Tags:          []zabbix.Tag{},                   // remove all tags
}})
```

- Fields where 0 or an empty text is a valid value are pointers. Set them with the built-in `new`.
- A list that is set replaces the current one: an empty list removes everything, and a `nil` list changes nothing.
- Fields with a fixed set of values have constants, e.g. `zabbix.SeverityHigh`. Combine the ones of a bitmask with `|`,
  e.g. `TLSAccept: zabbix.TLSPSK | zabbix.TLSCert`.

**The safest update is a new object with only the ID and the fields to change**, as above. You can also pass back or copy
an object from a Get method, but that has limits, and getting it wrong can remove data without an error. Read the
documentation of the type first: [Host](https://pkg.go.dev/github.com/nimok/nim-go-zabbix#Host),
[Macro](https://pkg.go.dev/github.com/nimok/nim-go-zabbix#Macro),
[Item](https://pkg.go.dev/github.com/nimok/nim-go-zabbix#Item) or
[Maintenance](https://pkg.go.dev/github.com/nimok/nim-go-zabbix#Maintenance).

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

Zabbix 8.0 also turns API access off by default for user roles other than Super admin: for all of them on a new install,
and for roles created after the upgrade on an upgraded one. Such a user can log in, but every call fails with
`No permissions to call "host.get"` (or whichever method was called). Turn on "Access to API" in the user's role
(Users → User roles), and check that its API allow list isn't empty: from 8.0 on, an empty one denies every method.

## Upgrading

[CHANGELOG.md](CHANGELOG.md) lists the changes in each release. [MIGRATION.md](MIGRATION.md) explains how to migrate from
v0.0.7 to v0.1.0.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to run the tests.

## License

nim-go-zabbix is released under the [MIT License](LICENSE).
