#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-test/compose.lifecycle-review.yml}"
COMPOSE_PROJECT_NAME="${COMPOSE_PROJECT_NAME:-openfms-v190-interruption}"
SIMULATOR_CONFIG="${SIMULATOR_CONFIG:-deploy/simulator/v189-calibration.yaml}"
SEED_SQL="${SEED_SQL:-}"
DURATION_SECONDS="${DURATION_SECONDS:-20}"
FAULT_TARGET="${FAULT_TARGET:-none}"
FAULT_AFTER_SECONDS="${FAULT_AFTER_SECONDS:-0}"
RUN_ID="${RUN_ID:-v190-$(date -u +%Y%m%dT%H%M%SZ)-$$}"
REPORT_DIR="${REPORT_DIR:-/tmp/openfms-v190-runs}"

compose() {
	docker compose -p "$COMPOSE_PROJECT_NAME" -f "$COMPOSE_FILE" "$@"
}

fail() {
	printf '%s\n' "ERROR: $*" >&2
	exit 1
}

psql_value() {
	compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "${POSTGRES_DB:-openfms}" -tA -c "$1" | tr -d '[:space:]'
}

case "$DURATION_SECONDS" in ''|*[!0-9]*) fail "DURATION_SECONDS must be a positive integer" ;; esac
case "$FAULT_AFTER_SECONDS" in ''|*[!0-9]*) fail "FAULT_AFTER_SECONDS must be a non-negative integer" ;; esac
[ "$DURATION_SECONDS" -gt 0 ] || fail "DURATION_SECONDS must be greater than zero"
[ "$FAULT_AFTER_SECONDS" -lt "$DURATION_SECONDS" ] || [ "$FAULT_AFTER_SECONDS" -eq 0 ] || fail "FAULT_AFTER_SECONDS must be less than DURATION_SECONDS"
[ -f "$SIMULATOR_CONFIG" ] || fail "simulator config not found: $SIMULATOR_CONFIG"
[ -f "$COMPOSE_FILE" ] || fail "compose file not found: $COMPOSE_FILE"
case "$FAULT_TARGET" in none|gateway|redis|backend|timescale) ;; *) fail "FAULT_TARGET must be none, gateway, redis, backend, or timescale" ;; esac

mkdir -p "$REPORT_DIR"
report="$REPORT_DIR/$RUN_ID.txt"
identities="$(awk -F '"' '/terminal_id:/ { if ($2 != "") printf "\047%s\047,", $2 }' "$SIMULATOR_CONFIG" | sed 's/,$//')"
[ -n "$identities" ] || fail "no quoted terminal_id values found in $SIMULATOR_CONFIG"

{
	printf 'run_id=%s\n' "$RUN_ID"
	printf 'started_at=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
	printf 'commit=%s\n' "$(git rev-parse HEAD 2>/dev/null || printf unknown)"
	printf 'compose_project=%s\n' "$COMPOSE_PROJECT_NAME"
	printf 'simulator_config=%s\n' "$SIMULATOR_CONFIG"
	printf 'fault_target=%s\n' "$FAULT_TARGET"
	printf 'fault_after_seconds=%s\n' "$FAULT_AFTER_SECONDS"
	printf 'identities=%s\n' "$identities"
} >"$report"

compose up -d timescale redis gateway backend >>"$report" 2>&1
attempt=0
until compose exec -T backend wget -qO- http://127.0.0.1:8080/ready >/dev/null 2>&1; do
	attempt=$((attempt + 1))
	[ "$attempt" -lt 60 ] || fail "backend did not become ready within 60 seconds"
	sleep 1
done

if [ -n "$SEED_SQL" ]; then
	[ -f "$SEED_SQL" ] || fail "seed SQL not found: $SEED_SQL"
	compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "${POSTGRES_DB:-openfms}" -v ON_ERROR_STOP=1 <"$SEED_SQL" >>"$report" 2>&1
fi

traffic_started_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
printf 'traffic_started_at=%s\n' "$traffic_started_at" >>"$report"
before="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ($identities) AND received_at >= '$traffic_started_at';")"
simulator_container="$(compose run -d --no-deps -v "$PWD/$SIMULATOR_CONFIG:/review.yaml:ro" simulator -config=/review.yaml -mode=demo-loop | tail -n 1 | tr -d '[:space:]')"
printf 'simulator_container=%s\n' "$simulator_container" >>"$report"

if [ "$FAULT_TARGET" != none ]; then
	sleep "$FAULT_AFTER_SECONDS"
	printf 'fault_started_at=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" >>"$report"
	compose restart "$FAULT_TARGET" >>"$report" 2>&1
	printf 'fault_recovered_at=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" >>"$report"
fi

remaining=$DURATION_SECONDS
if [ "$FAULT_TARGET" != none ]; then
	remaining=$((DURATION_SECONDS - FAULT_AFTER_SECONDS))
fi
sleep "$remaining"
compose stop "$simulator_container" >/dev/null 2>&1 || docker stop "$simulator_container" >/dev/null 2>&1 || true
docker logs "$simulator_container" >"$report.simulator.log" 2>&1 || true
docker rm "$simulator_container" >/dev/null 2>&1 || true
compose logs --no-color gateway >"$report.gateway.log" 2>&1 || true
gateway_connections="$(grep -c 'event=device_connected' "$report.gateway.log" || true)"
gateway_disconnects="$(grep -c 'event=device_disconnected' "$report.gateway.log" || true)"

after="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ($identities) AND received_at >= '$traffic_started_at';")"
sent="$(grep -c 'event=telemetry_sent' "$report.simulator.log" || true)"
delta=$((after - before))
{
	printf 'finished_at=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
	printf 'sent=%s\n' "$sent"
	printf 'gateway_connections=%s\n' "$gateway_connections"
	printf 'gateway_disconnects=%s\n' "$gateway_disconnects"
	printf 'db_before=%s\n' "$before"
	printf 'db_after=%s\n' "$after"
	printf 'db_delta=%s\n' "$delta"
	if [ "$sent" -gt 0 ] && [ "$delta" -gt 0 ]; then
		printf 'result=PASS\n'
	else
		printf 'result=FAIL\n'
	fi
} >>"$report"

cat "$report"
[ "$sent" -gt 0 ] || fail "simulator emitted no telemetry; report=$report"
[ "$delta" -gt 0 ] || fail "database telemetry count did not increase; report=$report"
