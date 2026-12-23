#!/usr/bin/env bash
# Starts a lum of its own for the end-to-end tests, on an empty database that
# is thrown away afterwards, with every external source off so the tests run
# offline.
set -euo pipefail

state=$(mktemp -d)
trap 'rm -rf "$state"' EXIT

# A settings file of its own, so a developer's lum.toml never reaches the tests.
: >"$state/lum.toml"
export LUM_CONFIG_FILE="$state/lum.toml"

export LUM_JWT_SECRET=end-to-end-tests-only-secret-0123456789
export LUM_ADDR=127.0.0.1:${LUM_E2E_PORT:-4180}
export LUM_DB_PATH="$state/lum.db"
export LUM_DATA_DIR="$state/data"
export LUM_INSTANCE_NAME=lum
export LUM_REGISTRATION=open
export LUM_METADATA_SOURCES=none
export LUM_METADATA_AGENT_SOURCES=none
export LUM_LOG_LEVEL=warn

cd "$(dirname "$0")/../.."
if [ -n "${LUM_E2E_BINARY:-}" ]; then
	"$LUM_E2E_BINARY"
else
	go run ./cmd/lum
fi
