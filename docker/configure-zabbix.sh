#!/usr/bin/env bash
# Adjusts a freshly started test Zabbix so it behaves like a single-box install.
# Run after wait-for-zabbix.sh.
set -euo pipefail

url="${TESTING_ZABBIX_URL:-http://localhost:8282/api_jsonrpc.php}"
user="${TESTING_ZABBIX_USER:-Admin}"
pass="${TESTING_ZABBIX_PASS:-zabbix}"

call() { # call METHOD PARAMS_JSON [TOKEN]
  local auth=()
  [[ -n "${3:-}" ]] && auth=(-H "Authorization: Bearer $3")
  curl -sf -X POST -H 'Content-Type: application/json-rpc' ${auth[@]+"${auth[@]}"} \
    -d "{\"jsonrpc\":\"2.0\",\"method\":\"$1\",\"params\":$2,\"id\":1}" "$url"
}

token=$(call user.login "{\"username\":\"$user\",\"password\":\"$pass\"}" | sed -n 's/.*"result":"\([^"]*\)".*/\1/p')
[[ -n "$token" ]] || { echo "configure-zabbix: login failed" >&2; exit 1; }

# Zabbix 8.0+: trapper items default to trapper_hosts={$TRAPPER.ALLOWED_HOSTS}, a global macro
# set to "127.0.0.1,::1" (an empty list now denies everything). history.push is checked
# against it, and here the frontend calls the server from another container, so open it up.
# The macro doesn't exist before 8.0, where an empty trapper_hosts already allows everyone.
macro_id=$(call usermacro.get '{"globalmacro":true,"output":["globalmacroid"],"filter":{"macro":"{$TRAPPER.ALLOWED_HOSTS}"}}' "$token" \
  | sed -n 's/.*"globalmacroid":"\([0-9]*\)".*/\1/p')
if [[ -n "$macro_id" ]]; then
  call usermacro.updateglobal "{\"globalmacroid\":\"$macro_id\",\"value\":\"0.0.0.0/0,::/0\"}" "$token" >/dev/null
  echo "configure-zabbix: {\$TRAPPER.ALLOWED_HOSTS} = 0.0.0.0/0,::/0"
fi

call user.logout '[]' "$token" >/dev/null || true
