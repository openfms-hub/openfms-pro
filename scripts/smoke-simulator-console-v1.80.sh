#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.yml}"
CONSOLE_URL="${CONSOLE_URL:-http://localhost:8090}"
IDENTITY="${SIMULATOR_CONSOLE_IDENTITY:-13800001002}"

compose() {
	docker compose -f "$COMPOSE_FILE" "$@"
}

psql_value() {
	compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "${POSTGRES_DB:-openfms}" -tA -c "$1" | tr -d '[:space:]'
}

info() {
	printf '%s\n' "==> $*"
}

fail() {
	printf '%s\n' "ERROR: $*" >&2
	exit 1
}

cleanup() {
	curl -fsS -X POST "$CONSOLE_URL/api/devices/sim-001/stop-reporting" >/dev/null 2>&1 || true
	curl -fsS -X POST "$CONSOLE_URL/api/devices/sim-001/disconnect" >/dev/null 2>&1 || true
}
trap cleanup EXIT

info "checking simulator console health"
curl -fsS "$CONSOLE_URL/health" | grep '"status":"ok"' >/dev/null || fail "console health check failed"

before="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ('$IDENTITY','0$IDENTITY');")"
info "telemetry before: $before"

payload="{\"gateway_host\":\"gateway\",\"gateway_port\":7611,\"protocol\":\"jtt808\",\"count\":1,\"identity_start\":\"$IDENTITY\",\"report_interval_seconds\":1,\"scenario\":\"shanghai-loop\"}"
curl -fsS -X POST "$CONSOLE_URL/api/devices/generate" -H 'Content-Type: application/json' -d "$payload" | grep '"id":"sim-001"' >/dev/null || fail "device generation failed"
curl -fsS -X POST "$CONSOLE_URL/api/devices/sim-001/connect" | grep '"connection_status":"online"' >/dev/null || fail "device connection failed"
curl -fsS -X POST "$CONSOLE_URL/api/devices/sim-001/start-reporting" | grep '"reporting_status":"reporting"' >/dev/null || fail "reporting start failed"

sleep 3

events="$(curl -fsS "$CONSOLE_URL/api/devices/sim-001/events")"
printf '%s' "$events" | grep '"message_id":"0x0200"' >/dev/null || fail "location event missing"
printf '%s' "$events" | grep '"message_id":"0x8001"' >/dev/null || fail "gateway ACK event missing"

after="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ('$IDENTITY','0$IDENTITY');")"
if [ "$after" -le "$before" ]; then
	fail "telemetry did not increase: before=$before after=$after"
fi
info "telemetry after: $after"
info "simulator console smoke passed"
