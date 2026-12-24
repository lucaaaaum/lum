#!/usr/bin/env bash
# Runs the app's end-to-end tests, or the files given (e2e/reader.test.mjs),
# without a screen, in the `desktop` shell, against LUM_E2E_BINARY (a lum with its interface) or the one Nix builds.
set -euo pipefail
cd "$(dirname "$0")/.."

if [ -z "${LUM_E2E_BINARY:-}" ] && [ -z "${LUM_E2E_APP:-}" ]; then
	LUM_E2E_BINARY=$(nix build ..#lum --no-link --print-out-paths)/bin/lum
	export LUM_E2E_BINARY
fi
export LIBGL_ALWAYS_SOFTWARE=1
# Only the virtual screen: never the developer's own, nor its portals.
unset WAYLAND_DISPLAY
export GDK_BACKEND=x11 GTK_USE_PORTAL=0 NO_AT_BRIDGE=1
# The virtual screen has no refresh for WebKitGTK's default renderer to follow,
# and without it no animation frame ever comes.
export WEBKIT_DISABLE_DMABUF_RENDERER=1

# An app already built, such as an installed package, brings its own lum.
[ -n "${LUM_E2E_APP:-}" ] || cargo build
# Runs one file on a screen of its own, with a window manager, so no window
# takes the keyboard from another's. The X server picks a free display, and at
# any density but 96 the driver's clicks miss their targets.
on_a_screen() {
	local chosen xvfb wm status=0
	chosen=$(mktemp)
	Xvfb -displayfd 3 -screen 0 1400x1000x24 -dpi 96 -nolisten tcp 3>"$chosen" 2>/dev/null &
	xvfb=$!
	until [ -s "$chosen" ]; do
		kill -0 "$xvfb"
		sleep 0.05
	done
	DISPLAY=:$(<"$chosen")
	export DISPLAY
	rm "$chosen"
	openbox 2>/dev/null &
	wm=$!
	timeout --kill-after=10 240 node --test "$1" || status=$?
	kill "$wm" "$xvfb"
	return "$status"
}

runs=()
for tests in ${*:-e2e/*.test.mjs}; do
	on_a_screen "$tests" &
	runs+=($!)
done
status=0
for run in "${runs[@]}"; do
	wait "$run" || status=1
done
exit $status
