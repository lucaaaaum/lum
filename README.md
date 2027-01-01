# lum

> [!WARNING]
> lum is a work in progress. It is not ready for real use yet: the API, the database schema and the storage layout may still change without notice or a migration path.

lum is a multi-user library manager: a server that keeps your e-books and catalogs them the way libraries do. It's for anyone whose collection has outgrown a folder of files.

## How it works

Users upload their files (EPUB or PDF) to `POST /api/v1/documents`. lum detects the format from the bytes, stores them once even when several users upload the same file, and reads the metadata embedded in EPUBs to tie the document to the edition it embodies, found or created by its ISBN.

The catalog follows the models libraries use (FRBR and its successor, IFLA LRM):

- a **work** is the abstract creation (*Dom Casmurro*);
- an **expression** is one realization of it (Machado de Assis' Portuguese text, or a given English translation);
- a **manifestation** is one edition of an expression (a publisher's 2019 paperback, with its ISBN);
- a **document** is the file you actually read.

Authors, translators, publishers and every other contributor are **agents**, credited at the level their work affects, with roles from the MARC relator list. Wherever a standard exists, lum stores its codes: ISBN and ISSN, BCP 47 language tags, ISO 3166 countries and EDTF dates such as `1564?` or `156X`, which a timestamp can't express.

## Building it

*Just use nix*:

```sh
nix build
```

It builds the web interface and embeds it in the binary. Without nix, build the interface first (Node.js 24), then lum (Go 1.26):

```sh
(cd web && npm ci && npm run build)
go build ./cmd/lum
```

A lum built without the interface still serves the API, and its pages say how to build the interface.

## Desktop app

lum also comes as an app for Linux. It opens a library kept on your computer, with nothing to set up, or one on a server. Each release carries it for `x86_64` and `aarch64`:

- **AppImage**: make it executable and open it (`chmod +x lum-desktop-*.AppImage`).
- **`.deb`**, for Debian 12, Ubuntu 22.04 and later: `sudo apt install ./lum-desktop-*.deb`.
- **Nix**: `nix run github:lucaaaaum/lum#lum-desktop`.

Installed from the `.deb` or Nix, it can open EPUB and PDF files from the file manager.

## Running it

lum keeps its catalog in a SQLite database and its files in a local directory, and creates both by itself at boot. It reads its settings from the environment:

| Variable              | Description                                                                                                       |
| --------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `LUM_JWT_SECRET`      | Secret that signs the login tokens, at least 32 bytes. Required.                                                  |
| `LUM_JWT_SECRET_FILE` | File holding that secret instead, for Docker secrets, systemd credentials, sops-nix or agenix. Don't set both.    |
| `LUM_ADDR`            | Address the API listens on. Defaults to `:8080`.                                                                  |
| `LUM_DB_PATH`         | SQLite database file. Defaults to `lum.db`.                                                                       |
| `LUM_DATA_DIR`        | Directory where uploaded files are stored. Defaults to `data`.                                                    |
| `LUM_JWT_TTL`         | How long a login token lasts, as a Go duration such as `24h` or `30m`. Defaults to `24h`.                         |
| `LUM_LOG_LEVEL`       | `debug`, `info`, `warn`, `error` or `fatal`. Defaults to `info`.                                                  |

Every setting can also go in a TOML file: `lum.example.toml` lists them all.

### On NixOS

The flake exposes a NixOS module that runs lum as a systemd service, keeping its database and files in `/var/lib/lum`:

```nix
{
  inputs.lum.url = "github:lucaaaaum/lum/v0.1.0";

  outputs =
    { nixpkgs, lum, ... }:
    {
      nixosConfigurations.host = nixpkgs.lib.nixosSystem {
        modules = [
          lum.nixosModules.lum
          (
            { config, ... }:
            {
              sops.secrets."lum/jwt-secret" = { };
              services.lum = {
                enable = true;
                jwtSecretFile = config.sops.secrets."lum/jwt-secret".path;
                settings = {
                  instance.name = "Biblioteca de Alexandria";
                  server.addr = "127.0.0.1:8080";
                };
              };
            }
          )
        ];
      };
    };
}
```

`settings` takes every key of `lum.example.toml`. Leave a setting out to let the administrator change it in lum: the ones set here are locked. Secrets stay out of the Nix store: `jwtSecretFile` is handed to lum as a systemd credential, so the secret file may stay readable by root alone, as sops-nix and agenix leave it, and `secretsFile` is an environment file, such as a sops-nix template, for `LUM_JWT_SECRET` or any other `LUM_` variable.

## Using it

The API lives under `/api/v1`. While it runs, its reference is at `/api/v1/docs`, and the OpenAPI spec at `/api/v1/openapi.json` (or `/api/v1/openapi.yaml`). The paths below are relative to `/api/v1`.

| Resource     | What it holds                    |
| ------------ | -------------------------------- |
| `/server`    | The instance's name and version  |
| `/auth`      | Registration and login           |
| `/users`     | The accounts                     |
| `/documents` | Uploaded files and their details |
| `/system`    | The instance settings            |

Logging in returns a JWT. Passwords are hashed with Argon2id, and usernames are compared case-insensitively, so `Machado` and `machado` are the same account.

See [ROADMAP.md](ROADMAP.md) for what comes next.

### With an AI assistant

An assistant that speaks the [Model Context Protocol](https://modelcontextprotocol.io) can search your library, read your books and organize your shelves. In lum's settings, under "AI assistants", create a token and run the command it shows, which for Claude Code is:

```bash
claude mcp add --scope user --transport http lum http://localhost:8080/mcp --header "Authorization: Bearer <token>"
```

## Contributing

We use nix flakes to provide dependencies across developers. The dev shell brings Go, gopls, the Go tools, ent and Node.js.

Settings for local runs go in a `.env` file at the repository root: copy `.env.example` and fill in `LUM_JWT_SECRET` (`openssl rand -base64 32` makes a good one). It is gitignored, and direnv loads it (see below).

[ARCHITECTURE.md](ARCHITECTURE.md) describes how the code is laid out. [DESIGN.md](DESIGN.md) holds the design rules every screen and theme follows. [AGENTS.md](AGENTS.md) holds the conventions every change follows and says where the rest live: in an `AGENTS.md` inside the directory each concerns (the domain model and the standards lum follows in `internal/domain/AGENTS.md`), and in [Agent Skills](https://agentskills.io) under `.agents/skills/` (the steps for changing the schema and for releases). They are plain Markdown, for any coding agent.

### Using direnv

We **highly** recommend using [direnv](https://direnv.net/) to load the dev shell automatically. You can install it with your package manager of choice, and then enable it in the project root:

```sh
printf 'use flake\ndotenv_if_exists\n' > .envrc
direnv allow
```

### Building the project

Regular Go builds work just fine and are recommended while developing:

```sh
go build ./...
go test ./...
go run ./cmd/lum
```

### Updating entities

Entities are defined in `ent/schema`. After changing them, regenerate the ent code and vendor its dependencies:

```sh
go generate ./ent
go mod tidy && go mod vendor
```

`vendor/` is committed, since the Nix build depends on it.

## License

lum is licensed under the [PolyForm Noncommercial License 1.0.0](LICENSE).
