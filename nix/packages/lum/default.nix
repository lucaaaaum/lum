{
  buildGoModule,
  src,
  ...
}:
buildGoModule rec {
  pname = "lum";
  version = "dev";
  inherit src;
  vendorHash = null;
  subPackages = [ "cmd/lum" ];
  # Static, so the binary attached to each GitHub release runs outside Nix.
  env.CGO_ENABLED = 0;
  ldflags = [ "-X main.version=${version}" ];
  meta.mainProgram = "lum";
}
