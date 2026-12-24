#!/usr/bin/env bash
# Runs the app's end-to-end tests without a screen, in the `desktop` shell,
# against LUM_E2E_BINARY (a lum with its interface) or the one Nix builds.
set -euo pipefail
cd "$(dirname "$0")/.."

export LUM_E2E_BINARY=${LUM_E2E_BINARY:-$(nix build ..#lum --no-link --print-out-paths)/bin/lum}
export LIBGL_ALWAYS_SOFTWARE=1

cargo build
xvfb-run --auto-servernum --server-args='-screen 0 1400x1000x24' \
	node --test --test-concurrency=2 e2e/*.test.mjs
