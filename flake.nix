{
  description = "lum, the powerful multi-user library manager";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs {
          inherit system;
        };
        shellPackages = with pkgs; [
          go
          gopls
          gotools
          go-tools
          ent-go
          nodejs
        ];
      in
      {
        packages = rec {
          lum-web = pkgs.callPackage ./nix/packages/lum-web/default.nix { src = self; };
          lum = pkgs.callPackage ./nix/packages/lum/default.nix {
            src = self;
            inherit lum-web;
          };
          default = lum;
        };
        checks = pkgs.lib.optionalAttrs pkgs.stdenv.hostPlatform.isLinux {
          nixos-module = import ./nix/tests/lum.nix self { inherit pkgs; };
        };
        devShells = {
          default = pkgs.mkShell {
            buildInputs = shellPackages;
          };
          # Only what `go test` needs, so CI doesn't build or fetch the rest.
          ci = pkgs.mkShell {
            buildInputs = [ pkgs.go ];
          };
          # Only what the interface's checks and build need.
          web = pkgs.mkShell {
            buildInputs = [ pkgs.nodejs ];
          };
        };
      }
    )
    // {
      nixosModules = rec {
        lum = import ./nix/modules/lum.nix self;
        default = lum;
      };
    };
}
