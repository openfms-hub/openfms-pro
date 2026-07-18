#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.yml}"
SIMULATOR_CONFIG="${SIMULATOR_CONFIG:-/app/deploy/simulator/openfms-demo.yaml}"
KNOWN_OBSERVED_IDS="${KNOWN_OBSERVED_IDS:-'13800001002','013800001002'}"
UNKNOWN_OBSERVED_IDS="${UNKNOWN_OBSERVED_IDS:-'13999990001','013999990001'}"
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

before_known="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ($KNOWN_OBSERVED_IDS);")"
before_unknown_seen="$(psql_value "SELECT COALESCE(SUM(seen_count), 0) FROM unknown_devices WHERE protocol = 'jtt808' AND identity_type = 'terminal_id' AND normalized_value IN ($UNKNOWN_OBSERVED_IDS);")"
before_unknown_formal="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ($UNKNOWN_OBSERVED_IDS);")"
info "known telemetry before: $before_known"
info "unknown seen_count before: $before_unknown_seen"
info "unknown formal telemetry before: $before_unknown_formal"

info "running simulator ci-once with $SIMULATOR_CONFIG"
compose run --rm simulator \
	-config="$SIMULATOR_CONFIG" \
	-mode=ci-once

after_known="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ($KNOWN_OBSERVED_IDS);")"
after_unknown_seen="$(psql_value "SELECT COALESCE(SUM(seen_count), 0) FROM unknown_devices WHERE protocol = 'jtt808' AND identity_type = 'terminal_id' AND normalized_value IN ($UNKNOWN_OBSERVED_IDS);")"
after_unknown_formal="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ($UNKNOWN_OBSERVED_IDS);")"
if [ "$after_known" -le "$before_known" ]; then
	fail "known telemetry did not increase: before=$before_known after=$after_known"
fi
if [ "$after_unknown_seen" -le "$before_unknown_seen" ]; then
	claimed_unknown_identity_count="$(psql_value "SELECT COUNT(*) FROM device_identities WHERE protocol = 'jtt808' AND identity_type = 'terminal_id' AND normalized_value IN ($UNKNOWN_OBSERVED_IDS) AND status NOT IN ('released', 'blocked');")"
	if [ "$claimed_unknown_identity_count" -lt 1 ] || [ "$after_unknown_formal" -le "$before_unknown_formal" ]; then
		fail "unknown seen_count did not increase and claimed identity telemetry did not increase: unknown_before=$before_unknown_seen unknown_after=$after_unknown_seen formal_before=$before_unknown_formal formal_after=$after_unknown_formal claimed_identities=$claimed_unknown_identity_count"
	fi
	info "unknown identity already claimed; formal telemetry increased instead"
fi
info "known telemetry after: $after_known"
info "unknown seen_count after: $after_unknown_seen"
info "unknown formal telemetry after: $after_unknown_formal"

backend_logs="$(compose logs --since="$STARTED_AT" backend)"
if printf '%s\n' "$backend_logs" | grep -q "failed to ingest telemetry"; then
	fail "backend failed to ingest telemetry during smoke window"
fi

gateway_logs="$(compose logs --since="$STARTED_AT" gateway)"
if printf '%s\n' "$gateway_logs" | grep '"level":"ERROR"' | grep -v '"codec":"teltonika-fmb"' >/dev/null; then
	fail "gateway emitted ERROR logs during smoke window"
fi

info "gateway smoke test passed"
