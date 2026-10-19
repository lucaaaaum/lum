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
        packages.default = pkgs.buildGoModule {
          pname = "lum";
          version = "0.0.0-alfa";
          src = ./.;
          vendorHash = null;
          subPackages = [ "cmd/lum" ];
        };
        devShells = {
          default = pkgs.mkShell {
            buildInputs = shellPackages;
          };
        };
      }
    );
}
