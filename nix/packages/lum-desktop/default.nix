{
  rustPlatform,
  cargo-tauri,
  pkg-config,
  wrapGAppsHook3,
  glib-networking,
  gtk3,
  librsvg,
  libsoup_3,
  webkitgtk_4_1,
  lum,
  src,
  ...
}:
rustPlatform.buildRustPackage {
  pname = "lum-desktop";
  version = "0.5.0";
  src = src + "/desktop";
  cargoLock.lockFile = src + "/desktop/Cargo.lock";
  nativeBuildInputs = [
    cargo-tauri.hook
    pkg-config
    wrapGAppsHook3
  ];
  buildInputs = [
    glib-networking
    gtk3
    librsvg
    libsoup_3
    webkitgtk_4_1
  ];
  # Named rather than installed beside the app, so both packages fit in one
  # profile.
  preFixup = ''
    gappsWrapperArgs+=(--set-default LUM_BINARY ${lum}/bin/lum)
  '';
  meta.mainProgram = "lum-desktop";
}
