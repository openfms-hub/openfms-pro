#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.yml}"
SIMULATOR_CONFIG="${SIMULATOR_CONFIG:-/app/deploy/simulator/formal-jtt808-demo.yaml}"
ASSET_CODE="${ASSET_CODE:-A1002}"
IDENTITY="${FORMAL_DEVICE_IDENTITY:-13800001002}"
PADDED_IDENTITY="${FORMAL_DEVICE_PADDED_IDENTITY:-0$IDENTITY}"
KNOWN_OBSERVED_IDS="'$IDENTITY','$PADDED_IDENTITY'"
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

info "checking formal JT/T 808 identity for asset $ASSET_CODE"
formal_identity_count="$(psql_value "SELECT COUNT(*) FROM device_identities identity JOIN devices device ON device.id = identity.device_id JOIN asset_device_bindings binding ON binding.device_id = device.id AND binding.status = 'active' JOIN assets asset ON asset.id = binding.asset_id WHERE asset.code = '$ASSET_CODE' AND identity.protocol = 'jtt808' AND identity.identity_type = 'terminal_id' AND identity.normalized_value = '$IDENTITY' AND identity.status NOT IN ('released', 'blocked');")"
if [ "$formal_identity_count" -lt 1 ]; then
	fail "formal JT/T 808 terminal_id=$IDENTITY is not bound to asset code=$ASSET_CODE"
fi

before_track="$(psql_value "SELECT COUNT(*) FROM telemetry_observations observation JOIN assets asset ON asset.id = observation.asset_id WHERE asset.code = '$ASSET_CODE' AND observation.protocol = 'jtt808' AND observation.observed_device_id IN ($KNOWN_OBSERVED_IDS);")"
before_snapshot_epoch="$(psql_value "SELECT COALESCE((SELECT EXTRACT(EPOCH FROM snapshot.last_telemetry_at)::BIGINT FROM asset_state_snapshots snapshot JOIN assets asset ON asset.id = snapshot.asset_id WHERE asset.code = '$ASSET_CODE'), 0);")"
before_diagnostics_epoch="$(psql_value "SELECT COALESCE((SELECT EXTRACT(EPOCH FROM MAX(last_telemetry_written_at))::BIGINT FROM ingestion_link_snapshots WHERE protocol = 'jtt808' AND observed_device_id IN ($KNOWN_OBSERVED_IDS)), 0);")"
before_unknown_seen="$(psql_value "SELECT COALESCE(SUM(seen_count), 0) FROM unknown_devices WHERE protocol = 'jtt808' AND identity_type = 'terminal_id' AND normalized_value IN ($KNOWN_OBSERVED_IDS);")"

info "formal telemetry before: $before_track"
info "asset snapshot epoch before: $before_snapshot_epoch"
info "diagnostics telemetry epoch before: $before_diagnostics_epoch"
info "known identity unknown seen_count before: $before_unknown_seen"

info "running simulator ci-once with formal identity $IDENTITY"
compose run --rm simulator \
	-config="$SIMULATOR_CONFIG" \
	-mode=ci-once

after_track="$(psql_value "SELECT COUNT(*) FROM telemetry_observations observation JOIN assets asset ON asset.id = observation.asset_id WHERE asset.code = '$ASSET_CODE' AND observation.protocol = 'jtt808' AND observation.observed_device_id IN ($KNOWN_OBSERVED_IDS);")"
after_snapshot_epoch="$(psql_value "SELECT COALESCE((SELECT EXTRACT(EPOCH FROM snapshot.last_telemetry_at)::BIGINT FROM asset_state_snapshots snapshot JOIN assets asset ON asset.id = snapshot.asset_id WHERE asset.code = '$ASSET_CODE'), 0);")"
after_diagnostics_epoch="$(psql_value "SELECT COALESCE((SELECT EXTRACT(EPOCH FROM MAX(last_telemetry_written_at))::BIGINT FROM ingestion_link_snapshots WHERE protocol = 'jtt808' AND observed_device_id IN ($KNOWN_OBSERVED_IDS)), 0);")"
after_unknown_seen="$(psql_value "SELECT COALESCE(SUM(seen_count), 0) FROM unknown_devices WHERE protocol = 'jtt808' AND identity_type = 'terminal_id' AND normalized_value IN ($KNOWN_OBSERVED_IDS);")"
formal_observation_count="$(psql_value "SELECT COUNT(*) FROM telemetry_observations observation JOIN device_identities identity ON identity.id = observation.identity_id JOIN assets asset ON asset.id = observation.asset_id WHERE asset.code = '$ASSET_CODE' AND observation.protocol = 'jtt808' AND observation.observed_device_id IN ($KNOWN_OBSERVED_IDS) AND identity.identity_type = 'terminal_id' AND identity.normalized_value = '$IDENTITY';")"
snapshot_binding_count="$(psql_value "SELECT COUNT(*) FROM asset_state_snapshots snapshot JOIN assets asset ON asset.id = snapshot.asset_id JOIN asset_device_bindings binding ON binding.asset_id = asset.id AND binding.device_id = snapshot.current_device_id AND binding.status = 'active' WHERE asset.code = '$ASSET_CODE';")"

if [ "$after_track" -le "$before_track" ]; then
	fail "formal telemetry did not increase for asset=$ASSET_CODE identity=$IDENTITY: before=$before_track after=$after_track"
fi
if [ "$after_snapshot_epoch" -le "$before_snapshot_epoch" ]; then
	fail "asset state snapshot did not advance for asset=$ASSET_CODE: before=$before_snapshot_epoch after=$after_snapshot_epoch"
fi
if [ "$after_diagnostics_epoch" -le "$before_diagnostics_epoch" ]; then
	fail "ingestion diagnostics did not advance for identity=$IDENTITY: before=$before_diagnostics_epoch after=$after_diagnostics_epoch"
fi
if [ "$after_unknown_seen" -ne "$before_unknown_seen" ]; then
	fail "formal identity was recorded as unknown: before=$before_unknown_seen after=$after_unknown_seen"
fi
if [ "$formal_observation_count" -lt 1 ]; then
	fail "formal telemetry rows are not linked to terminal_id identity=$IDENTITY"
fi
if [ "$snapshot_binding_count" -lt 1 ]; then
	fail "asset state current_device_id is not an active binding for asset=$ASSET_CODE"
fi

backend_logs="$(compose logs --since="$STARTED_AT" backend)"
if printf '%s\n' "$backend_logs" | grep -q "failed to ingest telemetry"; then
	fail "backend failed to ingest telemetry during v1.82 smoke window"
fi

gateway_logs="$(compose logs --since="$STARTED_AT" gateway)"
if printf '%s\n' "$gateway_logs" | grep '"level":"ERROR"' | grep -v '"codec":"teltonika-fmb"' >/dev/null; then
	fail "gateway emitted ERROR logs during v1.82 smoke window"
fi

info "formal telemetry after: $after_track"
info "asset snapshot epoch after: $after_snapshot_epoch"
info "diagnostics telemetry epoch after: $after_diagnostics_epoch"
info "known identity unknown seen_count after: $after_unknown_seen"
info "v1.82 formal device ingestion smoke passed"
