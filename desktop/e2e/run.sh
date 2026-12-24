#!/usr/bin/env bash
# Runs the app's end-to-end tests without a screen, in the `desktop` shell,
# against LUM_E2E_BINARY (a lum with its interface) or the one Nix builds.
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
# At any other density the driver's clicks miss their targets.
xvfb-run --auto-servernum --server-args='-screen 0 1400x1000x24 -dpi 96' \
	node --test --test-concurrency=2 e2e/*.test.mjs
