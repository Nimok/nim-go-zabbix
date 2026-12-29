ZABBIX_VERSION ?= 7.2
# Port of the frontend. Each port is a stack of its own, so stacks on different ports can run side by side.
ZABBIX_PORT ?= 8282
COMPOSE := docker compose -f docker/docker-compose-testing.yml

export ZABBIX_VERSION
export ZABBIX_PORT
export TESTING_ZABBIX_URL ?= http://localhost:$(ZABBIX_PORT)/api_jsonrpc.php
export TESTING_ZABBIX_USER ?= Admin
export TESTING_ZABBIX_PASS ?= zabbix
export TESTING_ZABBIX_VERSION ?= $(ZABBIX_VERSION)

.PHONY: test test-integration zabbix-up zabbix-down zabbix-logs zabbix-logs-once

# Fresh Zabbix, run all tests, tear down (also on failure).
# make test-integration ZABBIX_VERSION=8.0
test-integration: zabbix-up
	@status=0; go test -tags integration ./... -v -count=1 || status=$$?; \
	$(MAKE) --no-print-directory zabbix-down; exit $$status

# Start a fresh Zabbix (empty DB) and wait until the API accepts logins.
zabbix-up: zabbix-down
	$(COMPOSE) up -d
	./docker/wait-for-zabbix.sh
	./docker/configure-zabbix.sh

zabbix-down:
	$(COMPOSE) down -v --remove-orphans

zabbix-logs:
	$(COMPOSE) logs -f

# Run all tests against an already running Zabbix (make zabbix-up first).
test:
	go test -tags integration ./... -count=1

zabbix-logs-once:
	$(COMPOSE) logs --no-color
