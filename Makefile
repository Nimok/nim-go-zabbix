ZABBIX_VERSION ?= 7.2
COMPOSE := docker compose -f docker/docker-compose-testing.yml

export ZABBIX_VERSION
export TESTING_ZABBIX_URL ?= http://localhost:8282/api_jsonrpc.php
export TESTING_ZABBIX_USER ?= Admin
export TESTING_ZABBIX_PASS ?= zabbix
export TESTING_ZABBIX_VERSION ?= $(ZABBIX_VERSION)

.PHONY: test test-unit test-integration zabbix-up zabbix-down zabbix-logs zabbix-logs-once

# Fresh Zabbix, run the tests, tear down (also on failure).
# make test-integration ZABBIX_VERSION=8.0
test-integration: zabbix-up
	@status=0; go test ./... -v -count=1 -tags integration || status=$$?; \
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

# Run the tests against an already running Zabbix (make zabbix-up first).
test:
	go test ./... -count=1 -tags integration

# Run only the unit tests; no Zabbix needed.
test-unit:
	go test ./... -count=1

zabbix-logs-once:
	$(COMPOSE) logs --no-color
