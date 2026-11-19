#!/bin/sh
set -eu

# Delivery gate for the shared deploy stack.
ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
COMPOSE_FILE=${COMPOSE_FILE:-$ROOT_DIR/deploy/docker-compose.yml}
COMPOSE_PROJECT_NAME=${COMPOSE_PROJECT_NAME:-deploy}
BASE_URL=${BASE_URL:-http://localhost}
BACKEND_URL=${BACKEND_URL:-http://localhost:8080}
USERNAME=${DELIVERY_USERNAME:-admin}
PASSWORD=${DELIVERY_PASSWORD:-admin123}

fail() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }
info() { printf 'OK: %s\n' "$*"; }

cd "$ROOT_DIR"
[ -f VERSION ] || fail "VERSION is missing"
expected_version=$(tr -d '[:space:]' < VERSION)
[ -n "$expected_version" ] || fail "VERSION is empty"
branch=$(git branch --show-current)
head=$(git rev-parse HEAD)
short_head=$(git rev-parse --short=12 HEAD)
[ -n "$branch" ] || fail "detached HEAD is not allowed for delivery"
[ -z "$(git status --short)" ] || fail "worktree is dirty"
remote_head=$(git ls-remote origin "refs/heads/$branch" | awk 'NR == 1 { print $1 }')
[ "$remote_head" = "$head" ] || fail "origin/$branch ($remote_head) does not match HEAD ($head)"
info "source identity $expected_version $short_head on $branch matches origin"

compose() { docker compose -p "$COMPOSE_PROJECT_NAME" -f "$COMPOSE_FILE" "$@"; }
for service in backend gateway redis timescale frontend; do
  container_id=$(compose ps -q "$service")
  [ -n "$container_id" ] || fail "$service container was not found"
  status=$(docker inspect -f '{{.State.Status}}|{{if .State.Health}}{{.State.Health.Status}}{{end}}' "$container_id")
  case "$service:$status" in
    backend:running\|healthy|gateway:running\|healthy|redis:running\|healthy|timescale:running\|healthy|frontend:running\|) info "$service is $status" ;;
    *) fail "$service is not ready (reported: ${status:-unknown})" ;;
  esac
done

ready=$(curl -fsS "$BACKEND_URL/ready" 2>/dev/null || true)
case "$ready" in *'"status":"ok"'*) info "backend readiness is OK" ;; *) fail "backend readiness failed through $BACKEND_URL" ;; esac

html=$(curl -fsS "$BASE_URL/") || fail "frontend is unreachable at $BASE_URL"
asset=$(printf '%s\n' "$html" | sed -n 's/.*<script[^>]*src="\([^"]*\.js\)".*/\1/p' | head -n 1)
[ -n "$asset" ] || fail "frontend entry script was not found"
bundle=$(curl -fsS "$BASE_URL$asset") || fail "frontend entry script is unreachable"
printf '%s' "$bundle" | grep -F "$expected_version" >/dev/null || fail "running frontend does not contain VERSION $expected_version"
printf '%s' "$bundle" | grep -F "$short_head" >/dev/null || fail "running frontend does not contain build commit $short_head"
info "running frontend identity is $expected_version $short_head"

login_code=$(curl -sS -o /tmp/openfms-delivery-login.json -w '%{http_code}' \
  -H 'Content-Type: application/json' \
  -d "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\"}" \
  "$BASE_URL/api/auth/login")
rm -f /tmp/openfms-delivery-login.json
[ "$login_code" = 200 ] || fail "same-origin login returned HTTP $login_code"
info "same-origin login succeeded for $USERNAME"
info "delivery gate passed"
