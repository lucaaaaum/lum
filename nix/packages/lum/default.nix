{
  buildGoModule,
  lum-web,
  src,
  ...
}:
buildGoModule rec {
  pname = "lum";
  version = "0.3.0";
  inherit src;
  vendorHash = null;
  subPackages = [ "cmd/lum" ];
  # The binary serves the web interface, embedded from web/build/site.
  preBuild = ''
    rm -rf web/build/site
    cp -r ${lum-web} web/build/site
  '';
  # Static, so the binary attached to each GitHub release runs outside Nix.
  env.CGO_ENABLED = 0;
  ldflags = [ "-X main.version=${version}" ];
  meta.mainProgram = "lum";
}
