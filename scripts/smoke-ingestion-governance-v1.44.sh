#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.yml}"
ASSET_CODE="${ASSET_CODE:-A1002}"
KNOWN_OBSERVED_IDS="${KNOWN_OBSERVED_IDS:-'13800001002','013800001002'}"
UNKNOWN_OBSERVED_IDS="${UNKNOWN_OBSERVED_IDS:-'13999990001','013999990001'}"

compose() {
	docker compose -f "$COMPOSE_FILE" "$@"
}

psql_value() {
	value="$(compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "${POSTGRES_DB:-openfms}" -tA -c "$1")"
	printf '%s' "$value" | tr -d '[:space:]'
}

info() {
	printf '%s\n' "==> $*"
}

fail() {
	printf '%s\n' "ERROR: $*" >&2
	exit 1
}

info "checking v1.44 demo asset $ASSET_CODE"
asset_count="$(psql_value "SELECT COUNT(*) FROM assets WHERE code = '$ASSET_CODE';")"
if [ "$asset_count" -ne 1 ]; then
	fail "expected exactly one asset with code=$ASSET_CODE, got $asset_count"
fi

known_identity_count="$(psql_value "SELECT COUNT(*) FROM device_identities identity JOIN devices device ON device.id = identity.device_id JOIN asset_device_bindings binding ON binding.device_id = device.id AND binding.status = 'active' JOIN assets asset ON asset.id = binding.asset_id WHERE asset.code = '$ASSET_CODE' AND identity.protocol = 'jtt808' AND identity.identity_type IN ('phone', 'terminal_id') AND identity.normalized_value IN ($KNOWN_OBSERVED_IDS);")"
if [ "$known_identity_count" -lt 1 ]; then
	fail "known JT/T 808 identity for $ASSET_CODE was not found"
fi

before_asset_latest="$(psql_value "SELECT COALESCE((SELECT EXTRACT(EPOCH FROM snapshot.last_telemetry_at)::BIGINT FROM asset_state_snapshots snapshot JOIN assets asset ON asset.id = snapshot.asset_id WHERE asset.code = '$ASSET_CODE'), 0);")"
before_asset_track="$(psql_value "SELECT COUNT(*) FROM telemetry_observations observation JOIN assets asset ON asset.id = observation.asset_id WHERE asset.code = '$ASSET_CODE' AND observation.observed_device_id IN ($KNOWN_OBSERVED_IDS);")"
before_unknown_seen="$(psql_value "SELECT COALESCE(SUM(seen_count), 0) FROM unknown_devices WHERE protocol = 'jtt808' AND identity_type = 'terminal_id' AND normalized_value IN ($UNKNOWN_OBSERVED_IDS);")"
before_unknown_formal="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ($UNKNOWN_OBSERVED_IDS);")"
info "asset latest telemetry epoch before: $before_asset_latest"
info "asset track points before: $before_asset_track"
info "unknown seen_count before: $before_unknown_seen"
info "unknown formal telemetry before: $before_unknown_formal"

info "running gateway smoke as v1.44 wire-ingestion source"
COMPOSE_FILE="$COMPOSE_FILE" \
KNOWN_OBSERVED_IDS="$KNOWN_OBSERVED_IDS" \
UNKNOWN_OBSERVED_IDS="$UNKNOWN_OBSERVED_IDS" \
./scripts/smoke-gateway.sh

after_asset_latest="$(psql_value "SELECT COALESCE((SELECT EXTRACT(EPOCH FROM snapshot.last_telemetry_at)::BIGINT FROM asset_state_snapshots snapshot JOIN assets asset ON asset.id = snapshot.asset_id WHERE asset.code = '$ASSET_CODE'), 0);")"
after_asset_track="$(psql_value "SELECT COUNT(*) FROM telemetry_observations observation JOIN assets asset ON asset.id = observation.asset_id WHERE asset.code = '$ASSET_CODE' AND observation.observed_device_id IN ($KNOWN_OBSERVED_IDS);")"
after_unknown_seen="$(psql_value "SELECT COALESCE(SUM(seen_count), 0) FROM unknown_devices WHERE protocol = 'jtt808' AND identity_type = 'terminal_id' AND normalized_value IN ($UNKNOWN_OBSERVED_IDS);")"
after_unknown_formal="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ($UNKNOWN_OBSERVED_IDS);")"
asset_state_binding_count="$(psql_value "SELECT COUNT(*) FROM asset_state_snapshots snapshot JOIN assets asset ON asset.id = snapshot.asset_id JOIN asset_device_bindings binding ON binding.asset_id = asset.id AND binding.device_id = snapshot.current_device_id AND binding.status = 'active' WHERE asset.code = '$ASSET_CODE';")"
map_asset_rows="$(psql_value "SELECT COUNT(DISTINCT asset.id) FROM assets asset LEFT JOIN asset_device_bindings binding ON binding.asset_id = asset.id AND binding.status = 'active' WHERE asset.code = '$ASSET_CODE';")"

if [ "$after_asset_latest" -le "$before_asset_latest" ]; then
	fail "asset state latest telemetry did not advance for $ASSET_CODE: before=$before_asset_latest after=$after_asset_latest"
fi
if [ "$after_asset_track" -le "$before_asset_track" ]; then
	fail "asset track did not gain protocol-driven points for $ASSET_CODE: before=$before_asset_track after=$after_asset_track"
fi
if [ "$after_unknown_seen" -le "$before_unknown_seen" ]; then
	claimed_unknown_identity_count="$(psql_value "SELECT COUNT(*) FROM device_identities WHERE protocol = 'jtt808' AND identity_type = 'terminal_id' AND normalized_value IN ($UNKNOWN_OBSERVED_IDS) AND status NOT IN ('released', 'blocked');")"
	if [ "$claimed_unknown_identity_count" -lt 1 ] || [ "$after_unknown_formal" -le "$before_unknown_formal" ]; then
		fail "unknown device governance did not advance: unknown_before=$before_unknown_seen unknown_after=$after_unknown_seen formal_before=$before_unknown_formal formal_after=$after_unknown_formal claimed_identities=$claimed_unknown_identity_count"
	fi
	info "unknown identity already claimed; formal telemetry increased instead"
fi
if [ "$asset_state_binding_count" -lt 1 ]; then
	fail "asset state current_device_id is not an active binding for $ASSET_CODE"
fi
if [ "$map_asset_rows" -ne 1 ]; then
	fail "asset business subject must remain unique for $ASSET_CODE, got rows=$map_asset_rows"
fi

info "asset latest telemetry epoch after: $after_asset_latest"
info "asset track points after: $after_asset_track"
info "unknown seen_count after: $after_unknown_seen"
info "unknown formal telemetry after: $after_unknown_formal"
info "v1.44 ingestion governance smoke passed"
