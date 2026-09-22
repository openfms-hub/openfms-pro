#!/usr/bin/env sh
set -eu

# Fixed isolated project: this script must never restart the user deploy stack.
compose() {
  docker compose -p openfms-v187-e2e -f test/compose.lifecycle-review.yml "$@"
}
log_file="$(mktemp)"
cleanup() { rm -f "$log_file"; }
trap cleanup EXIT
compose run --rm -v "$PWD/test/simulator-lifecycle-review.yaml:/review.yaml:ro" simulator -config=/review.yaml -mode=ci-once >"$log_file" 2>&1 &
sim_pid=$!
attempt=0
while ! grep -q 'event=telemetry_sent' "$log_file"; do
  attempt=$((attempt + 1))
  if [ "$attempt" -ge 120 ] || ! kill -0 "$sim_pid" 2>/dev/null; then
    cat "$log_file"
    wait "$sim_pid" || true
    exit 1
  fi
  sleep 0.25
done
compose restart gateway
if ! wait "$sim_pid"; then
  cat "$log_file"
  exit 1
fi
grep -q 'point=10 ' "$log_file"
grep -q 'event=device_completed' "$log_file"
printf '%s\n' 'PASS: CLI completed all 10 route points after an in-flight Gateway restart.'
