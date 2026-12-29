# Contributing to nim-go-zabbix

## Running the tests

The unit tests don't need a Zabbix:

```
go test ./...
```

The integration tests need a running Zabbix, so they are only built with the `integration` build tag. With Docker
running, this runs both:

```
make test-integration                     # fresh Zabbix 7.2, run all tests, tear down
make test-integration ZABBIX_VERSION=8.0  # same, against another version
```

To iterate on a single test, keep the stack up:

```
make zabbix-up ZABBIX_VERSION=7.4   # fresh, empty DB; waits until the API accepts logins
go test -tags integration -run TestHostGet ./...
make zabbix-down
```

Without the tag, `go test` doesn't find the integration tests; it prints "no tests to run" and still passes. To run them
from VS Code, set `"go.buildTags": "integration"`. In other editors, pass `-tags=integration` both to the command that
runs the tests and to gopls (`"buildFlags": ["-tags=integration"]`).

Start a new test file that uses the live Zabbix with `//go:build integration`. Without it, the file doesn't compile in
`go test ./...`, because the connection settings are defined in `zabbix_test.go`, which has the tag.

To run several stacks at once, for example one per git worktree or per Zabbix version, give each its own port:

```
make test-integration ZABBIX_VERSION=7.0 ZABBIX_PORT=8283
```

Pass the same `ZABBIX_PORT` to the other `make` targets to reach that stack. If you run `go test` directly, set
`TESTING_ZABBIX_URL=http://localhost:8283/api_jsonrpc.php` instead.

The stack's database is on tmpfs, so `zabbix-up` always starts clean and switching versions
(downgrades included) just works. The frontend is on http://localhost:8282 (Admin / zabbix), or on the port you set.
The tests default to port 8282; set `TESTING_ZABBIX_URL`, `TESTING_ZABBIX_USER` and
`TESTING_ZABBIX_PASS` (or put them in a `.env` file) to point them elsewhere. Set
`TESTING_ZABBIX_VERSION=8.0` to also assert the server's version (`make` does this for you).

If something fails, `make zabbix-logs-once` prints the logs of the running stack (`make zabbix-logs` follows them).

## Pull requests

Open pull requests against `main`. CI runs the tests against Zabbix 7.0, 7.2, 7.4 and 8.0, so if a change depends on
the Zabbix version, run the tests against the versions it affects first.

If you change the public API or its behaviour, update the README too, including its table of supported API methods.
