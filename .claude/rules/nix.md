---
paths:
  - "flake.nix"
  - "flake.lock"
  - "nix/**/*"
  - ".github/**/*"
  - ".envrc"
  - "web/package.json"
  - "web/package-lock.json"
---

# Nix environment and packages

The dev environment is a Nix flake (`flake.nix`, loaded through direnv `use flake`). Its `default` shell provides `go`, `gopls`, `gotools`, `go-tools`, `ent-go` and `nodejs`; the `ci` shell brings only Go, what `go test` needs in CI, and the `web` shell only Node.js, for the interface's checks. The interface builds as `nix/packages/lum-web` (`.#lum-web`), which fetches each npm package by the integrity hash `package-lock.json` records (`importNpmLock`), so no hash needs updating when a dependency changes. The package lives in `nix/packages/lum` (`.#lum`, also the default), which copies `.#lum-web` into `web/build/site` before building: a static binary (`CGO_ENABLED=0`) whose `version` attribute reaches `main.version` through `-ldflags`. It is `dev` everywhere but on release tags (see the `release` skill, `.claude/skills/release/SKILL.md`); builds without it report the module version Go records, `(devel)` for a local build. `nix/modules/lum.nix` is the NixOS module, exposed as `nixosModules.lum` (also the default): `services.lum` runs lum as a hardened systemd service under its own user, writes `settings` (every key of `lum.example.toml`, typed) into the configuration file `LUM_CONFIG_FILE` names, leaving out the keys left unset, since a key the file sets is locked against the administrator, keeps the database and the files under `dataDir` (`/var/lib/lum`), and takes secrets only from outside the Nix store: `jwtSecretFile` as a systemd credential (`LoadCredential=`, read through `LUM_JWT_SECRET_FILE`), or `secretsFile` as an environment file, both fit for sops-nix or agenix. Its package defaults to the flake's own, built with the nixpkgs the flake pins. `nix/tests/lum.nix` boots it in a virtual machine (`checks.<system>.nixos-module`, Linux only), which CI runs on every PR.
