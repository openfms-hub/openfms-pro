#!/usr/bin/env sh
set -eu

GO_BIN="${GO_BIN:-}"
if [ -z "$GO_BIN" ]; then
	if command -v go >/dev/null 2>&1; then
		GO_BIN="go"
	elif [ -x /usr/local/go/bin/go ]; then
		GO_BIN="/usr/local/go/bin/go"
	else
		printf '%s\n' "go executable not found" >&2
		exit 127
	fi
fi

packages="$("$GO_BIN" list ./... | grep -v '/web/node_modules/')"

if [ -z "$packages" ]; then
	printf '%s\n' "no Go packages found" >&2
	exit 1
fi

# shellcheck disable=SC2086
"$GO_BIN" test $packages "$@"
