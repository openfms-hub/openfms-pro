#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.yml}"
DEMO_PHONE="${DEMO_PHONE:-13800001001}"
PLATFORM_DEVICE_ID="${PLATFORM_DEVICE_ID:-DEMO-SH-001}"
REPORT_COUNT="${REPORT_COUNT:-2}"
INTERVAL="${INTERVAL:-1s}"
STARTED_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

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

info "checking backend readiness"
compose exec -T backend wget -qO- http://127.0.0.1:8080/ready >/dev/null

info "checking gateway/backend service state"
compose ps gateway backend

device_exists="$(psql_value "SELECT COUNT(*) FROM devices WHERE phone = '$DEMO_PHONE';")"
if [ "$device_exists" != "1" ]; then
	fail "expected exactly one demo device with phone $DEMO_PHONE, got $device_exists"
fi

before_count="$(psql_value "SELECT COUNT(*) FROM telemetry WHERE device_id = '$PLATFORM_DEVICE_ID';")"
info "telemetry before: $before_count"

info "resetting demo device status to offline"
compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "${POSTGRES_DB:-openfms}" -c \
	"UPDATE devices SET status = 'offline' WHERE phone = '$DEMO_PHONE';" >/dev/null

info "running simulator: phone=$DEMO_PHONE reports=$REPORT_COUNT"
compose run --rm simulator \
	-host=gateway \
	-port=7611 \
	-protocol=jtt808 \
	-vehicles=1 \
	-phone="$DEMO_PHONE" \
	-interval="$INTERVAL" \
	-count="$REPORT_COUNT" \
	-alarm-rate=0

after_count="$(psql_value "SELECT COUNT(*) FROM telemetry WHERE device_id = '$PLATFORM_DEVICE_ID';")"
expected_count=$((before_count + REPORT_COUNT))
if [ "$after_count" -lt "$expected_count" ]; then
	fail "telemetry count did not increase enough: before=$before_count after=$after_count expected_at_least=$expected_count"
fi
info "telemetry after: $after_count"

status="$(psql_value "SELECT status FROM devices WHERE phone = '$DEMO_PHONE';")"
if [ "$status" != "offline" ]; then
	fail "expected final device status offline, got $status"
fi
info "device final status: $status"

backend_logs="$(compose logs --since="$STARTED_AT" backend)"
if printf '%s\n' "$backend_logs" | grep -q "device status ignored for unknown device"; then
	fail "backend reported unknown device during smoke window"
fi

gateway_logs="$(compose logs --since="$STARTED_AT" gateway)"
if printf '%s\n' "$gateway_logs" | grep -q '"level":"ERROR"'; then
	fail "gateway emitted ERROR logs during smoke window"
fi

info "gateway smoke test passed"
