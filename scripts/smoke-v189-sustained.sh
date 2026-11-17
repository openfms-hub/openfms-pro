#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-test/compose.lifecycle-review.yml}"
COMPOSE_PROJECT_NAME="${COMPOSE_PROJECT_NAME:-openfms-v189-sustained}"
SIMULATOR_CONFIG="${SIMULATOR_CONFIG:-deploy/simulator/v189-calibration.yaml}"
DURATION_SECONDS="${DURATION_SECONDS:-30}"
IDENTITY="${IDENTITY:-13800001002}"
IDENTITIES="${IDENTITIES:-}"
SEED_SQL="${SEED_SQL:-}"

compose() {
	docker compose -p "$COMPOSE_PROJECT_NAME" -f "$COMPOSE_FILE" "$@"
}

psql_value() {
	compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "${POSTGRES_DB:-openfms}" -tA -c "$1" | tr -d '[:space:]'
}

fail() {
	printf '%s\n' "ERROR: $*" >&2
	exit 1
}

case "$DURATION_SECONDS" in
	''|*[!0-9]*) fail "DURATION_SECONDS must be a positive integer" ;;
esac
[ "$DURATION_SECONDS" -gt 0 ] || fail "DURATION_SECONDS must be greater than zero"
[ -f "$SIMULATOR_CONFIG" ] || fail "simulator config not found: $SIMULATOR_CONFIG"

if [ -z "$IDENTITIES" ]; then
	IDENTITIES="$(awk -F '"' '/terminal_id:/ { if ($2 != "") printf "\047%s\047,", $2 }' "$SIMULATOR_CONFIG" | sed 's/,$//')"
	[ -n "$IDENTITIES" ] || IDENTITIES="'$IDENTITY','0$IDENTITY'"
fi

compose up -d timescale redis gateway backend >/dev/null
attempt=0
until compose exec -T backend wget -qO- http://127.0.0.1:8080/ready >/dev/null 2>&1; do
	attempt=$((attempt + 1))
	[ "$attempt" -lt 60 ] || fail "backend did not become ready within 60 seconds"
	sleep 1
done

if [ -n "$SEED_SQL" ]; then
	[ -f "$SEED_SQL" ] || fail "seed SQL not found: $SEED_SQL"
	compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "${POSTGRES_DB:-openfms}" -v ON_ERROR_STOP=1 < "$SEED_SQL" >/dev/null
fi

before="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ($IDENTITIES);")"
container_id="$(compose run -d --no-deps -v "$PWD/$SIMULATOR_CONFIG:/review.yaml:ro" simulator -config=/review.yaml -mode=demo-loop | tr -d '[:space:]')"
started_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
sleep "$DURATION_SECONDS"
compose stop "$container_id" >/dev/null 2>&1 || docker stop "$container_id" >/dev/null 2>&1 || true
logs="$(docker logs "$container_id" 2>&1 || true)"
docker rm "$container_id" >/dev/null 2>&1 || true

sent="$(printf '%s\n' "$logs" | grep -c 'event=telemetry_sent' || true)"
after="$(psql_value "SELECT COUNT(*) FROM telemetry_observations WHERE observed_device_id IN ($IDENTITIES);")"
delta=$((after - before))

[ "$sent" -gt 0 ] || fail "simulator emitted no telemetry during ${DURATION_SECONDS}s"
[ "$delta" -gt 0 ] || fail "database telemetry count did not increase: before=$before after=$after"

printf 'PASS: duration=%ss sent=%s persisted_delta=%s started_at=%s\n' "$DURATION_SECONDS" "$sent" "$delta" "$started_at"
