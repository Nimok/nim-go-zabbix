#!/usr/bin/env bash
# Waits until the Zabbix API can log in, which means the server has created the DB
# schema and the frontend accepts the DB version. The frontend answers HTTP 200 (and
# reports healthy) long before that, so polling "/" is not enough.
set -euo pipefail

url="${TESTING_ZABBIX_URL:-http://localhost:8282/api_jsonrpc.php}"
user="${TESTING_ZABBIX_USER:-Admin}"
pass="${TESTING_ZABBIX_PASS:-zabbix}"
timeout="${ZABBIX_WAIT_TIMEOUT:-300}"

body=$(printf '{"jsonrpc":"2.0","method":"user.login","params":{"username":"%s","password":"%s"},"id":1}' "$user" "$pass")

echo -n "Waiting for Zabbix API at $url "
deadline=$((SECONDS + timeout))
while (( SECONDS < deadline )); do
  resp=$(curl -s -X POST -H 'Content-Type: application/json-rpc' -d "$body" "$url" || true)
  if [[ "$resp" == *'"result"'* ]]; then
    echo " ready"
    exit 0
  fi
  echo -n "."
  sleep 3
done

echo " timed out after ${timeout}s; last response: ${resp:-<none>}" >&2
exit 1
