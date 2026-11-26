#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-test/compose.lifecycle-review.yml}"
COMPOSE_PROJECT_NAME="${COMPOSE_PROJECT_NAME:-openfms-v190-interruption}"
SIMULATOR_CONFIG="${SIMULATOR_CONFIG:-deploy/simulator/v190-interruption-smoke.yaml}"
SEED_SQL="${SEED_SQL:-test/seed-v190-interruption.sql}"
DURATION_SECONDS="${DURATION_SECONDS:-20}"
FAULT_TARGET="${FAULT_TARGET:-none}"
FAULT_AFTER_SECONDS="${FAULT_AFTER_SECONDS:-0}"
DRAIN_SECONDS="${DRAIN_SECONDS:-5}"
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
case "$DRAIN_SECONDS" in ''|*[!0-9]*) fail "DRAIN_SECONDS must be a non-negative integer" ;; esac
[ "$DURATION_SECONDS" -gt 0 ] || fail "DURATION_SECONDS must be greater than zero"
[ "$FAULT_AFTER_SECONDS" -lt "$DURATION_SECONDS" ] || [ "$FAULT_AFTER_SECONDS" -eq 0 ] || fail "FAULT_AFTER_SECONDS must be less than DURATION_SECONDS"
[ "$COMPOSE_PROJECT_NAME" != deploy ] || fail "refusing to run against shared deploy Compose project"
[ -f "$SIMULATOR_CONFIG" ] || fail "simulator config not found: $SIMULATOR_CONFIG"
[ -f "$COMPOSE_FILE" ] || fail "compose file not found: $COMPOSE_FILE"
case "$FAULT_TARGET" in none|gateway|redis|backend|timescale) ;; *) fail "FAULT_TARGET must be none, gateway, redis, backend, or timescale" ;; esac

mkdir -p "$REPORT_DIR"
report="$REPORT_DIR/$RUN_ID.txt"
identity_lines="$(sed -nE "s/.*terminal_id:[[:space:]]*['\"]?([0-9]+)['\"]?.*/\1/p" "$SIMULATOR_CONFIG")"
[ -n "$identity_lines" ] || fail "no terminal_id values found in $SIMULATOR_CONFIG"
identity_count="$(printf '%s\n' "$identity_lines" | awk 'NF { count++ } END { print count + 0 }')"
unique_identity_count="$(printf '%s\n' "$identity_lines" | awk 'NF && !seen[$0]++ { count++ } END { print count + 0 }')"
[ "$identity_count" -eq "$unique_identity_count" ] || fail "duplicate terminal_id values found in $SIMULATOR_CONFIG"
identities="$(printf '%s\n' "$identity_lines" | awk 'NF { printf "%s\047%s\047", separator, $0; separator="," }')"

{
	printf 'run_id=%s\n' "$RUN_ID"
	printf 'started_at=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
	printf 'commit=%s\n' "$(git rev-parse HEAD 2>/dev/null || printf unknown)"
	printf 'compose_project=%s\n' "$COMPOSE_PROJECT_NAME"
	printf 'simulator_config=%s\n' "$SIMULATOR_CONFIG"
	printf 'fault_target=%s\n' "$FAULT_TARGET"
	printf 'fault_after_seconds=%s\n' "$FAULT_AFTER_SECONDS"
	printf 'drain_seconds=%s\n' "$DRAIN_SECONDS"
	printf 'identity_count=%s\n' "$identity_count"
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
before="$(psql_value "SELECT COUNT(DISTINCT (device_id, ts, ingest_seq)) FROM telemetry_observations WHERE observed_device_id IN ($identities) AND received_at >= '$traffic_started_at';")"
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
docker stop "$simulator_container" >/dev/null 2>&1 || true
docker logs "$simulator_container" >"$report.simulator.log" 2>&1 || true
docker rm "$simulator_container" >/dev/null 2>&1 || true
compose logs --no-color gateway >"$report.gateway.log" 2>&1 || true

sent="$(grep -c 'event=telemetry_sent' "$report.simulator.log" || true)"
sent_unique="$(awk '
/event=telemetry_sent/ {
    identity = ""; message_id = ""; cycle = ""; point = ""
    for (i = 1; i <= NF; i++) {
        if ($i ~ /^protocol_device_id=/) { split($i, value, "="); identity = value[2] }
        if ($i ~ /^message_id=/) { split($i, value, "="); message_id = value[2] }
        if ($i ~ /^cycle=/) { split($i, value, "="); cycle = value[2] }
        if ($i ~ /^point=/) { split($i, value, "="); point = value[2] }
    }
    seen[identity SUBSEP message_id SUBSEP cycle SUBSEP point] = 1
}
END {
    count = 0
    for (key in seen) count++
    print count + 0
}' "$report.simulator.log")"
after=0
drain_attempt=0
while [ "$drain_attempt" -le "$DRAIN_SECONDS" ]; do
	after="$(psql_value "SELECT COUNT(DISTINCT (device_id, ts, ingest_seq)) FROM telemetry_observations WHERE observed_device_id IN ($identities) AND received_at >= '$traffic_started_at';")"
	[ "$after" -ge "$sent_unique" ] || [ "$drain_attempt" -eq "$DRAIN_SECONDS" ] || sleep 1
	[ "$after" -ge "$sent_unique" ] && break
	drain_attempt=$((drain_attempt + 1))
done
delta=$((after - before))
gap=$((sent_unique - delta))
{
	printf 'finished_at=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
	printf 'sent=%s\n' "$sent"
	printf 'sent_unique=%s\n' "$sent_unique"
	printf 'db_before=%s\n' "$before"
	printf 'db_after=%s\n' "$after"
	printf 'db_delta=%s\n' "$delta"
	printf 'reconciliation_gap=%s\n' "$gap"
	if [ "$sent_unique" -eq 0 ]; then
		printf 'result=FAIL\n'
		printf 'failure_reason=no_unique_telemetry_sent\n'
	elif [ "$gap" -eq 0 ]; then
		printf 'result=PASS\n'
	elif [ "$gap" -gt 0 ]; then
		printf 'result=FAIL\n'
		printf 'failure_reason=missing_persisted_observations\n'
	else
		printf 'result=FAIL\n'
		printf 'failure_reason=unexpected_extra_persisted_observations\n'
	fi
} >>"$report"

cat "$report"
[ "$sent_unique" -gt 0 ] || fail "simulator emitted no unique telemetry; report=$report"
[ "$gap" -eq 0 ] || fail "telemetry reconciliation failed: expected=$sent_unique actual=$delta gap=$gap; report=$report"
