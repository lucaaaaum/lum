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
        }
        // pkgs.lib.optionalAttrs pkgs.stdenv.hostPlatform.isLinux {
          lum-desktop = pkgs.callPackage ./nix/packages/lum-desktop/default.nix {
            src = self;
            inherit (self.packages.${system}) lum;
          };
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
          # The interface's end-to-end tests: lum itself, and the browsers
          # Playwright drives, from nixpkgs, since those it downloads do not
          # run on NixOS. @playwright/test is pinned to the same version.
          e2e = pkgs.mkShell {
            buildInputs = [
              pkgs.go
              pkgs.nodejs
            ];
            PLAYWRIGHT_BROWSERS_PATH = pkgs.playwright-driver.browsers-chromium;
            PLAYWRIGHT_SKIP_VALIDATE_HOST_REQUIREMENTS = "true";
          };
          # The desktop app: Tauri's toolchain, WebKitGTK and what drives the
          # app in its tests, without a screen.
          desktop = pkgs.mkShell {
            nativeBuildInputs = with pkgs; [
              cargo
              cargo-tauri
              dbus
              clippy
              pkg-config
              rustc
              rustfmt
              wrapGAppsHook3
              xdotool
              xvfb
              go
              nodejs
              openbox
            ];
            buildInputs = with pkgs; [
              glib-networking
              gtk3
              librsvg
              libsoup_3
              webkitgtk_4_1
            ];
            DBUS_SESSION_CONFIG = "${pkgs.dbus}/share/dbus-1/session.conf";
            GIO_EXTRA_MODULES = "${pkgs.glib-networking}/lib/gio/modules";
            # GTK ends the app when its file dialog finds no settings schemas,
            # which a system without a desktop does not have.
            shellHook = ''
              export XDG_DATA_DIRS=$GSETTINGS_SCHEMAS_PATH''${XDG_DATA_DIRS:+:$XDG_DATA_DIRS}
            '';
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
