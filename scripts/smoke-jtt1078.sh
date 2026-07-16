#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.yml}"
SIMULATOR_CONFIG="${SIMULATOR_CONFIG:-/app/deploy/simulator/jtt1078-demo.yaml}"
STARTED_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

compose() {
	docker compose -f "$COMPOSE_FILE" "$@"
}

info() {
	printf '%s\n' "==> $*"
}

fail() {
	printf '%s\n' "ERROR: $*" >&2
	exit 1
}

info "checking gateway service state"
compose ps gateway

info "running jtt1078 simulator ci-once with $SIMULATOR_CONFIG"
output="$(compose run --rm simulator -config="$SIMULATOR_CONFIG" -mode=ci-once 2>&1)"
printf '%s\n' "$output"

printf '%s\n' "$output" | grep 'media_session=ch1-front-camera-live' >/dev/null || fail "missing CH1 media session log"
printf '%s\n' "$output" | grep 'media_session=ch2-cabin-camera-unavailable' >/dev/null || fail "missing CH2 media session log"
printf '%s\n' "$output" | grep 'rtp_packets=3' >/dev/null || fail "missing CH1 RTP packet count"
printf '%s\n' "$output" | grep 'boundary=rtp_transport_only_no_media_object' >/dev/null || fail "missing RTP transport boundary marker"
printf '%s\n' "$output" | grep 'boundary=no_rtp_no_media_object' >/dev/null || fail "missing unavailable media boundary marker"

gateway_logs="$(compose logs --since="$STARTED_AT" gateway)"
if printf '%s\n' "$gateway_logs" | grep '"codec":"jtt1078"' | grep '"level":"ERROR"' >/dev/null; then
	fail "gateway emitted jtt1078 ERROR logs during smoke window"
fi
printf '%s\n' "$gateway_logs" | grep '"device":"860000000002"' >/dev/null || fail "gateway did not observe MDVR wire identity"
printf '%s\n' "$gateway_logs" | grep 'media packet observed' | grep 'rtp_transport_only_no_media_object' >/dev/null || fail "gateway did not observe RTP transport packet"

info "jtt1078 gateway smoke test passed"
