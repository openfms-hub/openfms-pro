#!/usr/bin/env sh
set -eu

COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.yml}"

info() {
	printf '%s\n' "==> $*"
}

info "running JT/T 808 + unknown device smoke"
COMPOSE_FILE="$COMPOSE_FILE" ./scripts/smoke-gateway.sh

info "running JT/T 1078 / MDVR control smoke"
COMPOSE_FILE="$COMPOSE_FILE" ./scripts/smoke-jtt1078.sh

info "simulator v1 smoke suite passed"
