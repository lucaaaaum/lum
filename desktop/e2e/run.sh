#!/usr/bin/env bash
# Runs the app's end-to-end tests, or the files given (e2e/reader.test.mjs),
# without a screen, in the `desktop` shell, against LUM_E2E_BINARY (a lum with its interface) or the one Nix builds.
set -euo pipefail
cd "$(dirname "$0")/.."

export LUM_E2E_BINARY=${LUM_E2E_BINARY:-$(nix build ..#lum --no-link --print-out-paths)/bin/lum}
export LIBGL_ALWAYS_SOFTWARE=1
# Only the virtual screen: never the developer's own, nor its portals.
unset WAYLAND_DISPLAY
export GDK_BACKEND=x11 GTK_USE_PORTAL=0 NO_AT_BRIDGE=1
# The virtual screen has no refresh for WebKitGTK's default renderer to follow,
# and without it no animation frame ever comes.
export WEBKIT_DISABLE_DMABUF_RENDERER=1

cargo build
# A screen for each file, with a window manager of its own, so no window takes the keyboard from another's. At
# any other density the driver's clicks miss their targets.
display=90
runs=()
for tests in ${*:-e2e/*.test.mjs}; do
	xvfb-run --auto-servernum --server-num=$((display += 10)) \
		--server-args='-screen 0 1400x1000x24 -dpi 96' \
		sh -c 'openbox & exec node --test "$1"' sh "$tests" &
	runs+=($!)
done
status=0
for run in "${runs[@]}"; do
	wait "$run" || status=1
done
exit $status
