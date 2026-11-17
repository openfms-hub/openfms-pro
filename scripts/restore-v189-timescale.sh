#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-test/compose.lifecycle-review.yml}"
COMPOSE_PROJECT_NAME="${COMPOSE_PROJECT_NAME:-openfms-v189-sustained}"
BACKUP_PATH="${BACKUP_PATH:-/tmp/openfms-v189-task4.dump}"
RESTORE_DB="${RESTORE_DB:-openfms_v189_restore}"

case "$RESTORE_DB" in
	''|*[!a-zA-Z0-9_]*|[0-9]*)
		printf '%s\n' "ERROR: RESTORE_DB must be a valid unquoted PostgreSQL identifier" >&2
		exit 1
		;;
esac
[ -f "$BACKUP_PATH" ] || { printf '%s\n' "ERROR: backup not found: $BACKUP_PATH" >&2; exit 1; }

compose() {
	docker compose -p "$COMPOSE_PROJECT_NAME" -f "$COMPOSE_FILE" "$@"
}

compose up -d timescale >/dev/null
attempt=0
until compose exec -T timescale pg_isready -U "${POSTGRES_USER:-openfms}" -d postgres >/dev/null 2>&1; do
	attempt=$((attempt + 1))
	[ "$attempt" -lt 60 ] || { printf '%s\n' "ERROR: timescale did not become ready within 60 seconds" >&2; exit 1; }
	sleep 1
done

exists="$(compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d postgres -At \
	-c "SELECT 1 FROM pg_database WHERE datname = '$RESTORE_DB'" | tr -d '[:space:]')"
if [ -z "$exists" ]; then
	compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d postgres -v ON_ERROR_STOP=1 \
		-c "CREATE DATABASE $RESTORE_DB" >/dev/null
else
	has_schema="$(compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "$RESTORE_DB" -At \
		-c "SELECT to_regclass('public.devices') IS NOT NULL" | tr -d '[:space:]')"
	if [ "$has_schema" = "t" ]; then
		has_rows="$(compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "$RESTORE_DB" -At \
			-c "SELECT EXISTS (SELECT 1 FROM devices LIMIT 1) OR EXISTS (SELECT 1 FROM telemetry_observations LIMIT 1)" | tr -d '[:space:]')"
		[ "$has_rows" = "f" ] || { printf '%s\n' "ERROR: restore target database is non-empty: $RESTORE_DB (choose a new RESTORE_DB)" >&2; exit 1; }
	fi
fi
compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "$RESTORE_DB" -v ON_ERROR_STOP=1 \
	-c 'SELECT timescaledb_pre_restore();' >/dev/null
cat "$BACKUP_PATH" | compose exec -T timescale pg_restore -U "${POSTGRES_USER:-openfms}" -d "$RESTORE_DB" \
	--exit-on-error --no-owner --no-privileges --disable-triggers
compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "$RESTORE_DB" -v ON_ERROR_STOP=1 \
	-c 'SELECT timescaledb_post_restore();' >/dev/null
compose exec -T timescale psql -U "${POSTGRES_USER:-openfms}" -d "$RESTORE_DB" -At \
	-c "SELECT 'devices=' || COUNT(*) FROM devices; SELECT 'bindings=' || COUNT(*) FROM asset_device_bindings; SELECT 'observations=' || COUNT(*) FROM telemetry_observations;"
