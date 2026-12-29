# Changelog

## v0.1.0

What the library already covered now works correctly on Zabbix 7.0 to 8.0, and the known breaking changes are done.
Upgrading from v0.0.7 needs code changes: see [MIGRATION.md](MIGRATION.md).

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
