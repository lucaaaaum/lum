{
  buildNpmPackage,
  importNpmLock,
  src,
  ...
}:
buildNpmPackage {
  pname = "lum-web";
  version = "dev";
  src = src + "/web";
  # Fetches each package by the integrity hash package-lock.json records, so
  # no hash of the whole set needs updating when a dependency changes.
  npmDeps = importNpmLock { npmRoot = src + "/web"; };
  npmConfigHook = importNpmLock.npmConfigHook;
  installPhase = ''
    runHook preInstall
    cp -r build/site $out
    runHook postInstall
  '';
}
