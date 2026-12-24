#!/usr/bin/env bash
# Builds the desktop app's AppImage and .deb around a static lum:
#
#   desktop-packages.sh <lum> <name> [version]
#
# writes <name>.AppImage and <name>.deb to the current directory. It runs
# outside Nix, on the oldest system the packages support, since a binary runs
# only where glibc is at least as new as the one it was linked with.
set -euo pipefail

lum=$(realpath "$1")
name=$2
version=${3:-0.0.0}
output=$PWD
cd "$(dirname "$0")/../../desktop"

triple=$(rustc --print host-tuple)
install -D "$lum" "target/sidecar/lum-$triple"
npx --yes @tauri-apps/cli@2.13.1 build --bundles appimage,deb --config "{
  \"version\": \"${version#v}\",
  \"bundle\": { \"externalBin\": [\"target/sidecar/lum\"] }
}"
cp target/release/bundle/appimage/*.AppImage "$output/$name.AppImage"
cp target/release/bundle/deb/*.deb "$output/$name.deb"
