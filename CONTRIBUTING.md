# Contributing to nim-go-zabbix

## Running the tests

The tests are integration tests and need a running Zabbix. With Docker running:

```
make test-integration                     # fresh Zabbix 7.2, run all tests, tear down
make test-integration ZABBIX_VERSION=8.0  # same, against another version
```

To iterate on a single test, keep the stack up:

```
make zabbix-up ZABBIX_VERSION=7.4   # fresh, empty DB; waits until the API accepts logins
go test -run TestHostGet ./...      # or run from your IDE
make zabbix-down
```

The stack's database is on tmpfs, so `zabbix-up` always starts clean and switching versions
(downgrades included) just works. The frontend is on http://localhost:8282 (Admin / zabbix).
The tests default to that instance; set `TESTING_ZABBIX_URL`, `TESTING_ZABBIX_USER` and
`TESTING_ZABBIX_PASS` (or put them in a `.env` file) to point them elsewhere. Set
`TESTING_ZABBIX_VERSION=8.0` to also assert the server's version (`make` does this for you).

If something fails, `make zabbix-logs-once` prints the logs of the running stack (`make zabbix-logs` follows them).

## Pull requests

Open pull requests against `main`. CI runs the tests against Zabbix 7.0, 7.2, 7.4 and 8.0, so if a change depends on
the Zabbix version, run the tests against the versions it affects first.

If you change the public API or its behaviour, update the README too, including its table of supported API methods.
