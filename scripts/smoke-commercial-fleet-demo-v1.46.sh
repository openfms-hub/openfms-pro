#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.yml}"
ASSET_CODE="${ASSET_CODE:-A1002}"
ASSET_NAME="${ASSET_NAME:-沪A1002}"
KNOWN_OBSERVED_IDS="${KNOWN_OBSERVED_IDS:-'13800001002','013800001002'}"
UNKNOWN_OBSERVED_IDS="${UNKNOWN_OBSERVED_IDS:-'13999990001','013999990001'}"
ALERT_TYPES="'sos','overspeed','power_off','vibration'"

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

assert_min() {
	label="$1"
	value="$2"
	min="$3"
	if [ "$value" -lt "$min" ]; then
		fail "$label expected >= $min, got $value"
	fi
	info "$label: $value"
}

info "checking backend readiness"
compose exec -T backend wget -qO- http://127.0.0.1:8080/ready >/dev/null

info "checking admin login baseline"
login_status="$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8080/api/auth/login -H 'Content-Type: application/json' -d '{"username":"admin","password":"admin123"}')"
if [ "$login_status" != "200" ]; then
	fail "admin/admin123 login expected HTTP 200, got $login_status"
fi

info "checking v1.46 static demo seed baseline"
tenant_count="$(psql_value "SELECT COUNT(*) FROM tenants WHERE slug = 'default' AND status = 'active';")"
org_count="$(psql_value "SELECT COUNT(*) FROM organizations WHERE tenant_id = (SELECT id FROM tenants WHERE slug = 'default') AND status = 'active';")"
asset_count="$(psql_value "SELECT COUNT(*) FROM assets WHERE code = '$ASSET_CODE' AND name = '$ASSET_NAME';")"
admin_account_count="$(psql_value "SELECT COUNT(*) FROM accounts WHERE username = 'admin' AND status = 'active';")"
known_identity_count="$(psql_value "SELECT COUNT(*) FROM device_identities identity JOIN devices device ON device.id = identity.device_id JOIN asset_device_bindings binding ON binding.device_id = device.id AND binding.status = 'active' JOIN assets asset ON asset.id = binding.asset_id WHERE asset.code = '$ASSET_CODE' AND identity.protocol = 'jtt808' AND identity.identity_type IN ('phone', 'terminal_id') AND identity.normalized_value IN ($KNOWN_OBSERVED_IDS);")"
driver_assignment_count="$(psql_value "SELECT COUNT(*) FROM driver_asset_assignments assignment JOIN assets asset ON asset.id = assignment.asset_id WHERE asset.code = '$ASSET_CODE' AND assignment.effective_to IS NULL;")"
media_evidence_count="$(psql_value "SELECT COUNT(*) FROM media_objects media JOIN assets asset ON asset.id = media.asset_id WHERE asset.code = '$ASSET_CODE';")"

assert_min "active default tenant" "$tenant_count" 1
assert_min "active organizations" "$org_count" 3
assert_min "demo asset $ASSET_CODE / $ASSET_NAME" "$asset_count" 1
assert_min "active admin account" "$admin_account_count" 1
assert_min "known JT/T 808 identity bound to $ASSET_CODE" "$known_identity_count" 1
assert_min "active driver assignment for $ASSET_CODE" "$driver_assignment_count" 1
assert_min "media evidence or placeholder for $ASSET_CODE" "$media_evidence_count" 1

info "running v1.44 ingestion governance smoke"
COMPOSE_FILE="$COMPOSE_FILE" \
ASSET_CODE="$ASSET_CODE" \
KNOWN_OBSERVED_IDS="$KNOWN_OBSERVED_IDS" \
UNKNOWN_OBSERVED_IDS="$UNKNOWN_OBSERVED_IDS" \
./scripts/smoke-ingestion-governance-v1.44.sh

info "running v1.45 JT/T 808 alert smoke"
COMPOSE_FILE="$COMPOSE_FILE" \
ASSET_CODE="$ASSET_CODE" \
./scripts/smoke-jtt808-alerts-v1.45.sh

info "checking v1.46 dynamic business baseline"
track_count="$(psql_value "SELECT COUNT(*) FROM telemetry_observations observation JOIN assets asset ON asset.id = observation.asset_id WHERE asset.code = '$ASSET_CODE';")"
current_state_count="$(psql_value "SELECT COUNT(*) FROM asset_state_snapshots snapshot JOIN assets asset ON asset.id = snapshot.asset_id WHERE asset.code = '$ASSET_CODE' AND snapshot.last_telemetry_at IS NOT NULL;")"
open_alert_type_count="$(psql_value "SELECT COUNT(DISTINCT alert.type) FROM alerts alert JOIN assets asset ON asset.id = alert.asset_id WHERE asset.code = '$ASSET_CODE' AND alert.type IN ($ALERT_TYPES) AND alert.status <> 'closed';")"
event_type_count="$(psql_value "SELECT COUNT(DISTINCT event.event_type) FROM events event JOIN assets asset ON asset.id = event.asset_id WHERE asset.code = '$ASSET_CODE' AND event.event_type IN ($ALERT_TYPES);")"
unknown_or_claimed_count="$(psql_value "SELECT (SELECT COUNT(*) FROM unknown_devices WHERE protocol = 'jtt808' AND identity_type = 'terminal_id' AND normalized_value IN ($UNKNOWN_OBSERVED_IDS)) + (SELECT COUNT(*) FROM device_identities WHERE protocol = 'jtt808' AND identity_type = 'terminal_id' AND normalized_value IN ($UNKNOWN_OBSERVED_IDS) AND status NOT IN ('released', 'blocked'));")"
unique_asset_subject_count="$(psql_value "SELECT COUNT(DISTINCT asset.id) FROM assets asset LEFT JOIN asset_device_bindings binding ON binding.asset_id = asset.id AND binding.status = 'active' WHERE asset.code = '$ASSET_CODE';")"
audit_table_ready="$(psql_value "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'audit_logs';")"

assert_min "track points for $ASSET_CODE" "$track_count" 10
assert_min "current asset state for $ASSET_CODE" "$current_state_count" 1
assert_min "open JT/T 808 alert types for $ASSET_CODE" "$open_alert_type_count" 4
assert_min "JT/T 808 event types for $ASSET_CODE" "$event_type_count" 4
assert_min "unknown or claimed demo identity" "$unknown_or_claimed_count" 1
assert_min "audit log table readiness" "$audit_table_ready" 1

if [ "$unique_asset_subject_count" -ne 1 ]; then
	fail "asset business subject must remain unique for $ASSET_CODE, got $unique_asset_subject_count"
fi
info "unique asset business subject for $ASSET_CODE: $unique_asset_subject_count"

info "v1.46 commercial fleet demo smoke passed"
