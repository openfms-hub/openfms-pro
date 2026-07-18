#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.yml}"
ASSET_CODE="${ASSET_CODE:-A1002}"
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

alert_epoch_expr() {
	type="$1"
	printf "SELECT COALESCE((SELECT EXTRACT(EPOCH FROM MAX(alert.last_seen_at))::BIGINT FROM alerts alert JOIN assets asset ON asset.id = alert.asset_id WHERE asset.code = '%s' AND alert.type = '%s' AND alert.status <> 'closed'), 0);" "$ASSET_CODE" "$type"
}

before_sos="$(psql_value "$(alert_epoch_expr sos)")"
before_overspeed="$(psql_value "$(alert_epoch_expr overspeed)")"
before_power_off="$(psql_value "$(alert_epoch_expr power_off)")"
before_vibration="$(psql_value "$(alert_epoch_expr vibration)")"
info "alert last_seen before: sos=$before_sos overspeed=$before_overspeed power_off=$before_power_off vibration=$before_vibration"

info "running v1.44 ingestion smoke as v1.45 alert source"
COMPOSE_FILE="$COMPOSE_FILE" ./scripts/smoke-ingestion-governance-v1.44.sh

attempt=0
while [ "$attempt" -lt 30 ]; do
	after_sos="$(psql_value "$(alert_epoch_expr sos)")"
	after_overspeed="$(psql_value "$(alert_epoch_expr overspeed)")"
	after_power_off="$(psql_value "$(alert_epoch_expr power_off)")"
	after_vibration="$(psql_value "$(alert_epoch_expr vibration)")"
	if [ "$after_sos" -gt "$before_sos" ] &&
		[ "$after_overspeed" -gt "$before_overspeed" ] &&
		[ "$after_power_off" -gt "$before_power_off" ] &&
		[ "$after_vibration" -gt "$before_vibration" ]; then
		break
	fi
	attempt=$((attempt + 1))
	sleep 1
done

if [ "$after_sos" -le "$before_sos" ]; then
	fail "SOS alert did not update for $ASSET_CODE: before=$before_sos after=$after_sos"
fi
if [ "$after_overspeed" -le "$before_overspeed" ]; then
	fail "overspeed alert did not update for $ASSET_CODE: before=$before_overspeed after=$after_overspeed"
fi
if [ "$after_power_off" -le "$before_power_off" ]; then
	fail "power_off alert did not update for $ASSET_CODE: before=$before_power_off after=$after_power_off"
fi
if [ "$after_vibration" -le "$before_vibration" ]; then
	fail "vibration alert did not update for $ASSET_CODE: before=$before_vibration after=$after_vibration"
fi

open_types="$(psql_value "SELECT COUNT(DISTINCT alert.type) FROM alerts alert JOIN assets asset ON asset.id = alert.asset_id WHERE asset.code = '$ASSET_CODE' AND alert.type IN ($ALERT_TYPES) AND alert.status <> 'closed';")"
if [ "$open_types" -lt 4 ]; then
	fail "expected 4 open JT/T 808 alert types for $ASSET_CODE, got $open_types"
fi

event_types="$(psql_value "SELECT COUNT(DISTINCT event.event_type) FROM events event JOIN assets asset ON asset.id = event.asset_id WHERE asset.code = '$ASSET_CODE' AND event.event_type IN ($ALERT_TYPES);")"
if [ "$event_types" -lt 4 ]; then
	fail "expected 4 JT/T 808 event types for $ASSET_CODE, got $event_types"
fi

info "alert last_seen after: sos=$after_sos overspeed=$after_overspeed power_off=$after_power_off vibration=$after_vibration"
info "v1.45 JT/T 808 alerts smoke passed"
