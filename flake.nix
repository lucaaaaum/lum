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
        ];
      in
      {
        packages = rec {
          lum = pkgs.callPackage ./nix/packages/lum/default.nix { src = self; };
          default = lum;
        };
        devShells = {
          default = pkgs.mkShell {
            buildInputs = shellPackages;
          };
          # Only what `go test` needs, so CI doesn't build or fetch the rest.
          ci = pkgs.mkShell {
            buildInputs = [ pkgs.go ];
          };
        };
      }
    );
}
