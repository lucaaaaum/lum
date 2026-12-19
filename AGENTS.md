# AGENTS.md

This file provides guidance to coding agents working with code in this repository.

## Project

lum is a multi-user library manager written in Go. It is an HTTP API built with [Huma v2](https://huma.rocks) on top of `net/http` (`humago` adapter). Persistence uses [Ent](https://entgo.io). The project is at the bootstrap stage: `cmd/lum/main.go` loads its settings from a TOML file and the environment (`internal/infra/config`), migrates and opens a SQLite database (`internal/infra/database`, `modernc.org/sqlite`, `lum.db` by default), opens the local file storage (`data/` by default), starts the background job queue (River), which arranges the stored files into the library layout and, when a metadata source is enabled, looks cataloged editions up, and serves the API (`:8080` by default). The endpoints are `POST /auth/register` and `POST /auth/login`, the only ones that need no bearer token; for users `GET /users`, `POST /users` (administrator only), `GET /users/me`, `GET` / `PATCH /users/me/settings` and `GET /users/{user_id}`; for documents `POST /documents` (multipart upload), `GET /documents`, `GET /documents/{document_id}`, `PATCH /documents/{document_id}` and `GET /documents/{document_id}/file/download`; and for the catalog `GET /manifestations`, `/works`, `/expressions` and `/agents`, each with `/{id}`, plus `/works/{id}/expressions`, `/agents/{id}/names` and `/agents/{id}/relations`. Unit tests cover the programs (the API's startup and shutdown, and the migration generator, which also checks that the migrations match the Ent schema), the handlers (authentication, registration, visibility and catalog reading, through `humatest`), catalog queries, the identifier rules, the MARC relators, metadata cleaning, cataloging and enrichment, the download name and policy, the unit of work, the migrations, the metadata lookup worker and the infrastructure services (configuration loader, JWT, Argon2id, file storage, EPUB metadata extractor and Open Library). The ones that need a database run SQLite in memory or in a temporary directory, so `go test ./...` needs nothing installed.

Every behavior a user could reasonably want another way is configurable, but ships with a default good enough that an ordinary user never has to touch it. When a behavior is decided, pick that default first, and add the setting that changes it to the roadmap when it is not built at once.

[ROADMAP.md](ROADMAP.md) lists what will be done, one line per item, with no explanations. [ARCHITECTURE.md](ARCHITECTURE.md) describes only what is implemented.

After every code change, reread ARCHITECTURE.md and ROADMAP.md and bring them in line with the code:

- Update ARCHITECTURE.md wherever the change adds, alters or removes something it describes, and update this file when the change affects a convention.
- When the change ships a roadmap item, check it (`- [x]`) instead of removing it. Remove an entry only when it is dropped for good and will never be implemented.

## Architecture

This is a **Domain-Driven Design** codebase, and **the domain knows nothing of persistence**: Ent depends on the domain to map it into tables, never the other way.

- **Ubiquitous language**: entity and field names come from the standards (FRBR / IFLA LRM, RDA, MARC, BIBFRAME…). Use them in code, API and docs, and do not invent synonyms.
- **Domain**: `internal/domain` holds types, rules and contracts with no notion of storage or wire formats. It never imports Ent, and its structs carry no `json` or other encoding tags.
- **Entities**: the Ent entities are the persistence model, used as they are by the application and the handlers. Read them from the generated structs, and change them only through Ent builders (`u.Update().SetName(…).Save(ctx)`), so validators, defaults and hooks always run.
- **Value objects**: field types with real behavior, or whose values the domain needs (ISBN, EDTF date, username, contribution roles…), are Go types in `internal/domain` bound to the field through `GoType`. Field-level rules that only concern storage (normalization, formatting) live in Ent validators and hooks.
- **Invariants**: rules that span several fields or entities and must hold for every write (no self-relation, no reverse relation…) are Ent hooks or CHECK constraints.
- **Application services**: use-case rules (permissions, multi-step workflows) live in `internal/application`, as plain functions on Ent entities. Add a repository only where it encapsulates real access logic, never as a generic CRUD wrapper over what Ent already generates. Queries must apply the same normalization as writes (for example PRECIS on a username, or `identifiers.NormalizeISBN` on an ISBN, before `Where`), because hooks run only on mutations.
- **Crossing into the domain**: the domain never receives an entity. Its callers convert entities into domain structs at the boundary.
- **Domain contracts**: `internal/domain` holds the interfaces the domain depends on and pure domain rules; `internal/infra` holds their concrete adapters. Third-party SDK types never cross into the domain or the application.
- **API layer (Huma)**: never return or accept Ent structs. Each entity has one DTO plus one constructor from the entity, in its `internal/application/<context>` package (`documents.DocumentDto` / `documents.FromEntity(*ent.Document)`), reused by every endpoint. Each resource has one response type wrapping it (`DocumentResponse{Body *documents.DocumentDto}`), and each operation has its own input struct, because create and update accept different fields. DTO fields carry `doc:` (and `enum:` for Ent enums) tags, since they define the OpenAPI contract. A record embedded in another's DTO uses a summary type (`documents.AgentSummaryDto`, `WorkSummaryDto`, `ManifestationSummaryDto`…) rather than the full DTO, and each DTO constructor documents the edges it reads, which the query loading it (`withManifestationDetails`…) must load. An `enum:` tag listing values the domain also declares is checked against its `Values()` by a test, so the two cannot drift.

### Source layout

`internal/` holds exactly three top-level directories, one per DDD layer. Never create another directory directly under `internal/`. Put every new package under one of the three, as a subpackage:

- `internal/domain/`: domain contracts, such as the interfaces the domain depends on (`auth.TokenService`, `hashing.HashService`, `documents.StorageService`, `documents.MetadataExtractor` with its `documents.Metadata` struct, `documents.MetadataSource`), value objects and enums bound to Ent fields (`identifiers.Scheme`, the contribution roles in `catalog`, `sharing.Visibility`, `auth.Role`) and the instance policies (`auth.Registration`, `auth.UserVisibility`, `sharing.DownloadPolicy`), and pure domain rules shared by Ent hooks and queries (`identifiers.NormalizeISBN`, `identifiers.NormalizeISSN`, `Scheme.Normalize`, `catalog.MatchKey`) or by the application (the MARC relator list, `catalog.ParseRelator` and `catalog.CreditFor`).
- `internal/application/`: application services (use cases), such as cataloging, enrichment and the library layout (`internal/application/documents`: `Catalog`, `LookupQuery`, `Enrich`, `Arrange`), accounts and settings (`internal/application/users`: `Register`, `CreateAccount`, `Settings`, `UpdateSettings`), the visibility predicates (`documents.VisibleTo`, `users.VisibleTo`), the download name (`documents.DownloadName`), the DTOs with their entity→DTO constructors (`documents.DocumentDto`, `users.UserDto`), and the unit of work (`internal/application/uow`).
- `internal/infra/`: concrete implementations and anything that talks to the outside world: JWT, Argon2id, configuration loading (`internal/infra/config`), the database connection and its migrations (`internal/infra/database`), local file storage (`internal/infra/documents/filesystem`), the EPUB metadata extractor (`internal/infra/documents/metadata`) and the Open Library metadata source (`internal/infra/documents/openlibrary`). River's background workers live outside `internal/`, in `cmd/lum/workers`, next to the handlers.

### Unit of work

Every HTTP operation runs in exactly one database transaction, opened and closed by `uow.Manager`. Nothing else begins, commits or rolls back a transaction.

- Each handler exposes `MapEndpoints(huma.API)`, which opens a `huma.NewGroup` tagged with the resource name and registers its operations through the route helpers in `cmd/lum/handlers/routes.go` (`get`, `post`, `patch`…, taking optional `func(*huma.Operation)` modifiers), never with `huma.Get` / `huma.Post` directly. `newReadWriteRouters(group, manager)` returns a `read` and a `write` router; choosing one declares whether the operation writes. `Manager.Read` asks for a read-only transaction, which the SQLite driver (`modernc.org/sqlite`) does not enforce, but it opens it with a plain `BEGIN`; `Manager.Write` gets `BEGIN IMMEDIATE` from the `_txlock=immediate` in the DSN `database.Open` builds, so write units queue on `busy_timeout` instead of failing with `SQLITE_BUSY` when a read turns into a write. Creating operations set `o.DefaultStatus = http.StatusCreated`.
- Every operation requires a bearer token: the route helpers apply `requireToken`, which declares the `bearer` security scheme, and the `Authenticate` middleware (registered on the API in `main`) rejects requests to such operations without a valid token, with `401` and the `WWW-Authenticate` challenge of RFC 6750. Pass the `public` modifier for the few that need none (registration, login). An operation gets its user with `currentUser(ctx)`, which loads the account in the unit of work, so a role change or deletion applies at once; administrator-only operations call `requireAdmin` and add the `adminOnly` modifier for their `403`.
- Resources a user may not see answer `404`, as if they did not exist, never `403`; `403` is for a resource the user sees but may not change. Visibility rules are predicates in the application layer (`documents.VisibleTo`, `users.VisibleTo`), applied to every query that reads those entities, counts included.
- An operation is `func(context.Context, *Input) (*Output, error)`. Huma binds and validates `Input` before the wrapper runs; the wrapper then runs the operation in the transaction and commits before Huma writes the response, so a failed commit never reaches the client as a success.
- Errors map to HTTP in `toStatusError`: a `huma.StatusError` (e.g. `huma.Error404NotFound(...)`) passes through, Ent not-found → 404, Ent validation errors → 422, unique-constraint violations → 409, other constraint errors (such as a missing referenced row) → 422, anything else → logged and 500.
- The unit of work opens the `*sql.Tx` itself and binds an Ent client to it (with a driver that makes Ent's own multi-statement transactions join it). Handlers get that client with `uow.Client(ctx)` and hold no `*ent.Client` of their own.
- Work outside the database that the transaction cannot undo, such as a file written to storage, registers its compensation with `uow.OnRollback(ctx, func())`. Compensations run, newest first, when the unit does not commit (an error, a panic or a failed commit), as `CreateDocument` does to delete the bytes it stored.
- Work outside the database that must wait for the commit, such as removing a moved file's old path that readers of the previous state may still open, registers with `uow.OnCommit(ctx, func())`. It runs, in registration order, only after a successful commit, as `documents.Arrange` does.
- Never keep a transaction open across slow external calls (metadata APIs, for example): split the work into separate `Read` / `Write` units around them.

## Environment and commands

The dev environment is a Nix flake (`flake.nix`, loaded through direnv `use flake`). Its `default` shell provides `go`, `gopls`, `gotools`, `go-tools` and `ent-go`; the `ci` shell brings only Go, what `go test` needs in CI. The package lives in `nix/packages/lum` (`.#lum`, also the default): a static binary (`CGO_ENABLED=0`) whose `version` attribute reaches `main.version` through `-ldflags`. It is `dev` everywhere but on release tags (see *Branches and releases*); builds without it report the module version Go records, `(devel)` for a local build.

```bash
go run ./cmd/lum                  # start the API (needs LUM_JWT_SECRET, see below)
go build ./...
go vet ./...
go test ./...
.github/scripts/coverage.sh       # run the tests and measure the coverage (--require fails below the minimum)
go generate ./ent                 # regenerate Ent code after editing ent/schema/*
go run ./cmd/migrations <name>    # write the migration for a schema change, e.g. add_series
go run -mod=mod entgo.io/ent/cmd/ent new <Name>   # scaffold a new schema
nix build .#lum                    # build the static lum binary into result/
```

### Changing the schema

After changing anything under `ent/schema/`, regenerate Ent and write the migration for the change:

```bash
go generate ./ent
go mod tidy && go mod vendor     # always: generation leaves the Ent CLI's deps in go.sum
go run ./cmd/migrations <name>   # e.g. add_series
```

Migrations are versioned SQL files under `internal/infra/database/migrations/`, embedded in the binary and applied at boot by `database.Migrate` (golang-migrate). `cmd/migrations` diffs the Ent schema against what the existing files describe, by replaying them with Atlas on a throwaway in-memory SQLite database, and writes a new `<timestamp>_<name>.up.sql` plus `atlas.sum`. The schema only rolls forward: there are no down migrations, so undo a change with a new migration. Never edit a committed migration (`atlas.sum` makes the next generation fail if one changes), and review the generated SQL before committing it. When a change needs existing data handled (renaming a column, which Atlas plans as a drop and an add, or a new required column on a table with rows), edit the new, uncommitted file by hand, rewrite `atlas.sum` with `go run ./cmd/migrations -hash`, and check that `go run ./cmd/migrations <name>` then reports that the migrations already match the Ent schema.

SQLite alters most columns by rebuilding the table (create a new one, copy, drop the old, rename). `database.Migrate` therefore runs with foreign keys off, on a connection of its own, since SQLite ignores `PRAGMA foreign_keys` inside the transaction each migration runs in, and dropping the old table with them on would cascade into its children. It runs `PRAGMA foreign_key_check` once every migration is in and stops the boot if a row lost its parent.

A migration that fails midway leaves golang-migrate's `schema_migrations` row marked dirty, and the API refuses to boot until it is cleared: undo or finish the failed statements by hand, then set the row to the last fully applied version with `dirty = 0`.

Removing a schema doesn't remove its generated code: delete `ent/<entity>/` and `ent/<entity>*.go` by hand before regenerating. Nor does the generated migration drop tables, including the join table of a removed many-to-many edge: add the `DROP TABLE` to it by hand, as above.

### Configuration

The API reads its settings from a TOML file and from environment variables, through `config.Load()` in `internal/infra/config`, with precedence default < file < environment. The file is the one `LUM_CONFIG_FILE` names (an error if it is missing), else the first that exists of `./lum.toml`, `$XDG_CONFIG_HOME/lum/lum.toml`, `~/.config/lum/lum.toml` and `/etc/lum/lum.toml`; without one, lum runs on defaults and the environment. Only that one file is read, never several merged. Its keys are grouped in tables by subject (`lum.example.toml` lists them all), an unknown key or a value of the wrong TOML type is an error, an empty `metadata.sources` turns lookups off, and relative paths in it are read against the file's own directory, while those in the environment stay relative to the working directory. A secret set in the environment, in either form, replaces both forms in the file.

| Variable | File key | Default | Meaning |
|---|---|---|---|
| `LUM_JWT_SECRET` / `LUM_JWT_SECRET_FILE` | `auth.jwt_secret` / `auth.jwt_secret_file` | none, required | HS256 signing secret, at least 32 bytes. The `_FILE` form reads it from a file (Docker secrets, systemd `LoadCredential=`, agenix/sops-nix); setting both is an error. |
| `LUM_ADDR` | `server.addr` | `:8080` | Listen address. |
| `LUM_DB_PATH` | `database.path` | `lum.db` | SQLite database file. The `foreign_keys` pragma is always on and is not configurable. |
| `LUM_DATA_DIR` | `storage.data_dir` | `data` | Root directory of the local file storage. Every `File.path` is relative to it. |
| `LUM_JWT_TTL` | `auth.jwt_ttl` | `24h` | Token lifetime, in Go duration syntax. |
| `LUM_LOG_LEVEL` | `log_level` | `info` | `debug`, `info`, `warn`, `error` or `fatal`. |
| `LUM_MAX_UPLOAD_SIZE` | `server.max_upload_size` | `536870912` (512 MiB) | Largest request body `POST /documents` accepts, in bytes. Bigger uploads get `413`. |
| `LUM_METADATA_SOURCES` | `metadata.sources` | `openlibrary` | External catalogs that fill in what a file leaves out, comma-separated, in order of preference. Only `openlibrary` exists so far; `none` turns lookups off. |
| `LUM_REGISTRATION` | `auth.registration` | `closed` | Who may create an account once the administrator's, always the first one, exists: `closed` leaves it to the administrator (`POST /users`), `open` lets anyone register. |
| `LUM_USER_VISIBILITY` | `auth.user_visibility` | `user_choice` | Whether users see one another's accounts: `public`, `private`, or `user_choice`, where each user decides and accounts are private until they do. Users always see their own, and the administrator sees them all. |
| `LUM_DOCUMENT_DOWNLOAD` | `documents.download` | `owner_choice` | Whether users who see a Document may download its whole file: `allowed`, `forbidden`, or `owner_choice`, where each Document's `downloadable` decides. The owner always may; the administrator gets no exception. |
| `LUM_LIBRARY_LAYOUT` | `library.layout` | `organized` | Where stored files go: `organized` files a cataloged one as `Author/Work/Title (language, publisher, year).ext` and moves it when the catalog changes its place, `fixed` places it once and never moves it, `flat` keeps every file under `uncataloged/`. |
| `LUM_LIBRARY_TEMPLATE` | `library.template` | `{author}/{work}/{title}. {part} ({language}, {publisher}, {year})` | Where the layout places a cataloged file: directories and a file name separated by `/`, mixing text with the fields `{author}`, `{authors}`, `{work}`, `{title}`, `{subtitle}`, `{part}`, `{language}`, `{publisher}`, `{year}`, `{isbn}` and `{translator}`. Text around a field the edition lacks is dropped with it. Files already stored move to the new template on the next start. |

- Every variable is prefixed with `LUM_`. Every secret also accepts a `_FILE` variant (`_file` in the file), and secrets never have a default: a missing secret stops startup.
- Only `main` calls `config.Load()`. Other packages receive the values through their constructors and never read the environment or the file themselves.
- `Load()` reports every invalid setting at once (`errors.Join`), naming the variable or the file and key that holds it. Add new settings to the `Config` struct, the `settings` table in `config.go` (variable, file key, TOML type, whether it is a path, and how it applies), the tests, `.env.example`, `lum.example.toml` and this table.
- For development, copy `.env.example` to `.env` (git-ignored), or `lum.example.toml` to `lum.toml` (git-ignored too). The `.envrc` loads `.env` with `dotenv_if_exists`.

### Vendoring

`vendor/` is committed, and the Nix build depends on it (`vendorHash = null`). Whenever `go.mod` changes, including when `go generate` pulls in new Ent dependencies, run `go mod tidy && go mod vendor`. While `vendor/` is out of sync, `go build` and gopls report missing `entgo.io/ent/dialect/...` packages even though the code is fine. In that case, `GOFLAGS=-mod=mod` works as a temporary bypass.

### Tests

Tests use the standard library only (table-driven, no assertion library) and live next to the code they cover, in `<file>_test.go`, so unexported functions are tested directly. Run them with `go test ./...`, or `go test ./path/to/pkg -run TestName` for a single test.

- Every program's `main` only calls `run` with what it takes from the process (`os.Getenv`, `os.ReadFile`, `os.Args`, a context) and exits with its error, so the tests call `run` and the whole program is covered. `run` returns errors instead of calling `log.Fatal`, and stops when its context ends.
- `.github/scripts/coverage.sh` measures the coverage of the hand-written code (every package under `cmd/` and `internal/`, not what Ent generates) across all the tests. The minimum is 90%, held by that script: CI fails every PR below it, and the release workflow checks the merged commit again before tagging. Cover a new behavior with tests in the same PR, error paths included.

### Branches and releases

The repository follows Git Flow without a `develop` branch. Work for a version gathers in `release/vX.Y.Z`, branched from `main`, through ordinary PRs; urgent fixes go in `hotfix/vX.Y.Z`, branched from `main`. `main` only takes those two kinds of branch, and every merge into it is a release. From 1.0 on, a major that still needs fixes after the next one is out gets a `support/vN` branch, cut from the parent of its latest tag (the merge commit, so the branch stays `dev`), which only takes `hotfix/vN.Y.Z` branches created from it; 0.x gets none. Never bump a version by hand: the branch name is the version.

- `.github/scripts/release-version.sh` holds the release rules: `main` takes `release/` and `hotfix/` branches of a version greater than every tag, `support/vN` (N ≥ 1) only `hotfix/vN.Y.Z` of a version greater than every `vN.*` tag. It prints the version, the previous tag of the line (where release notes start) and whether the release is the latest, as step outputs.
- `.github/workflows/ci.yml` runs on every PR: `nix build .#lum` on `x86_64-linux` and `aarch64-linux` (so a release never builds a system for the first time after its tag is out) and the tests through `nix develop .#ci --command .github/scripts/coverage.sh`, which requires the minimum coverage, both skipped when the PR only changes Markdown files at the root, and, for PRs into `main` or `support/vN`, the release rules. The skips happen inside the jobs, not through `paths-ignore`, so the checks a ruleset requires are always reported.
- `.github/workflows/release.yml` runs when such a PR is merged: it requires the minimum coverage of the merged commit, checks the release rules again, commits the version into `nix/packages/lum/default.nix` on a commit of its own, off the merged branch, tags that commit `vX.Y.Z` (so a flake pinned to the tag builds that version, while the branch stays `dev`), builds the static binary for `x86_64-linux` and `aarch64-linux`, and publishes the GitHub release with them and notes generated from the PRs merged since the line's previous tag, marked as the latest release only when it went into `main`.

## Code style

- **Clarity over comments.** Avoid writing code comments as much as you possibly can. Make the code explain itself through names, small functions and plain control flow. Before adding a comment, check whether a better name or a clearer structure would make it unnecessary.
- **Comments explain *why*, never *how*.** When a comment is truly needed, it records the reason behind a decision that the code cannot show on its own: a standard being followed, a constraint, or a non-obvious trade-off. Never write a comment that describes what the code does or how it works: if the code needs that, it is not clear enough, and adding a comment instead of fixing the design is sloppy design. Exported Go doc comments are the one other case, and they too state what the API promises and why, not how it is implemented. Keep comments short and true when the code changes, and never leave commented-out code, TODOs or notes about the change history. Struct tags such as Huma's `doc:` are not comments: they define the OpenAPI contract and stay.
- **`Id`, never `ID`**, in the identifiers we write (`DocumentId`, `GetDocumentById`, `ownerId`). Only the code Ent generates keeps `ID` (`OwnerID`, `document.ByID`).
- **Production code never knows tests exist.** Write code that is testable by design, for example by taking its dependencies as plain function parameters, but never shape it, name it or comment it around tests. Do not wrap parameters in a struct just to inject them; pass the functions directly.
- **Order functions and methods by call order, depth first.** A function comes right before the functions it calls, in the order it calls them, and each callee is followed by its own callees before the caller's next callee. If A calls B and D, and B calls C, the order in the file is A, B, C, D. A function called from several places goes after its first caller in that order.

## Examples and test data

In comments, documentation, examples and tests, use fictional names or historical figures (Machado de Assis, Ada Lovelace…), never real names of contributors, users or other living private people. This applies to usernames, account names and any personal data in fixtures as well.

## Ent: what to edit and what is generated

- Hand-written code lives only in `ent/schema/`. Everything else under `ent/` (`client.go`, `mutation.go`, `migrate/`, the per-entity packages, …) is generated by `go generate ./ent`. Never edit it by hand.
- When you rename or delete a schema, also delete its generated files (`ent/<name>/`, `ent/<name>.go`, `ent/<name>_*.go`). The generator does not remove them.
- Schema conventions:
  - Every catalog entity embeds `BaseMixin` (`ent/schema/mixin.go`). It provides the UUIDv7 primary key `id` plus `created_at` / `updated_at`, which are always set in UTC. Do not declare these fields by hand. `Country` is the exception: it is reference data keyed by its ISO code.
  - String fields always set `MaxLen`.
  - A field is required only when the standards make it essential (for example the title, an agent's name, an identifier's value). Everything else is `Optional()`.
  - Language fields use `validateLanguageTag` (`language.go`).
  - Bibliographic dates are declared through `EDTFDateMixin{Name: ..., Comment: ...}` (`date.go`), never as plain fields. The mixin adds the EDTF string field, validates it, and adds an indexed `<name>_sort` column (Unix time of the earliest bound, or of the latest one for open starts such as `/1616`). A hook keeps that column in sync, so never set it directly; sort and range-query on it instead of on the string.
  - Names and titles cataloging looks up are declared with `MatchKeyMixin{Field: ..., MaxLen: ...}` (`matchkey.go`), which adds an indexed `<field>_key` column holding `catalog.MatchKey` of the field, kept in sync by a hook (`Agent.name` and `sort_name`, `AgentName.name`, `Work.title`, `Manifestation.title`, `Expression.title`). Query it with the key of the input, never set it directly. Rows written before the column existed have it NULL. Search (`?q=`) matches a part of the key (`<Field>KeyContains(catalog.MatchKey(q))`).
  - Entities listed alphabetically declare `SortKeyMixin{Preferred: "sort_title", Fallback: "title", MaxLen: ...}` (`sortkey.go`), which adds an indexed `sort_key` column holding `catalog.MatchKey` of the preferred field, or of the fallback when it is empty (`Work`, `Manifestation`, `Agent` with `sort_name` / `name`). Its hook reads the stored value of the field a mutation leaves alone, which only `UpdateOne` can do, so a bulk `Update` must set both fields or neither. Listings order by `sort_key`, then `id`. Migrations that add these columns fill existing rows with SQLite's `lower()`, an approximation the next write of each row corrects.
  - Enums whose values the domain also needs (contribution roles, identifier schemes…) are declared in `internal/domain` with a `Values()` method and used through `field.Enum(...).GoType(...)`, never duplicated with `Values(...)`.
  - FK columns are named after their edge, `<edge>_id` (`agent_id`, `manifestation_id`, `source_id`), declared as edge fields (`field.UUID("manifestation_id", uuid.UUID{})` plus `.Field("manifestation_id")` on the edge) instead of the names Ent derives (`manifestation_documents`). The edge is usually named after the entity, and after its role when the table references that entity more than once, or itself (`source_id` / `target_id`).
  - Comments are in English.
- Don't flip an edge's direction (`edge.To` ↔ `edge.From`) on an existing relation: Ent derives the FK column name from it, so the column would be renamed and existing data orphaned.
- `ent/generate.go` holds the `go:generate` directive and enables the `sql/versioned-migration` feature, which `cmd/migrations` needs. Never apply the schema with `client.Schema.Create`: every change goes through a migration (see *Changing the schema*).
- Because schemas declare hooks, Ent registers hooks, defaults and validators in the separate package `lum/ent/runtime`. Any program that creates an Ent client **must** `import _ "lum/ent/runtime"`; without it, UUID defaults, timestamps, validators and hooks silently do nothing. Writes that bypass the Ent client (raw SQL) also skip the hooks.
- Hooks use the generated, typed mutation API (`hook.On`, `*gen.<Entity>Mutation`, `m.Scheme()`), so the compiler checks field names. The catch: the schema then imports generated code. When you add a field and a hook that uses it, run `go generate` once **without** the hook first. When you rename or remove something a hook references, update the hook **before** running `go generate`, or comment it out, generate, and restore it. Otherwise the schema fails to compile and nothing gets generated.
- Many-to-many relations with no extra columns use plain `edge.To` / `edge.From(...).Ref(...)`, and Ent creates the join table. The inverse `edge.From(...).Ref(...)` is required: without it Ent makes the edge one-to-many, with an FK on the target that lets each target row belong to a single owner.
- Relations that carry data (such as a role) are modeled as an ordinary entity with two 1:N edges. Do **not** use `edge.Through`: Ent forces a unique index on the edge pair, which would forbid the same agent having several roles on the same target.

### Dates and times

- **System timestamps** (`created_at`, `updated_at`, and later things such as "last read at") are `time.Time` in UTC, serialized as RFC 3339.
- **Bibliographic dates** (an agent's begin and end, when a work was created, when an expression was created, publication date) are **EDTF strings** (ISO 8601-2), not `time.Time`. They are often partial or uncertain (`1564?`, `156X`, `-0350`). They are also calendar dates rather than instants, so a timestamp would add a time zone that can shift them by a day. An unknown date is left unset (NULL), never `""`.

### Deletion rules

Every FK sets its `OnDelete` explicitly with `entsql.OnDelete` on the `edge.To` side:

- **Cascade** applies to rows that have no meaning without their parent: contributions (when the agent or the target is deleted), a Work's Expressions, and a Manifestation's identifiers. Ent's join tables always cascade.
- **Restrict** applies to a File while Documents reference it, because other Documents may share the same bytes. Deleting a Document never deletes its File; removing unreferenced Files is application-level cleanup, like orphan Agents.
- **SetNull** applies to rows that stand on their own: Documents when their Manifestation is deleted (a file outlives its catalog record), and country references.
- A `User` and its `UserPassword` and `UserSettings` are cascaded (a credential or a preference has no meaning without its account). A User's Documents use **SetNull** for now, so deleting a user keeps their files without an owner. This is a placeholder: the intended behavior is configurable (per instance or per document), and since an FK cannot read a setting, it will be application-level deletion logic.
- Removing *orphans*, such as an Agent no longer referenced by anything, is **not** an FK cascade, because FKs cascade from parent to child, never back up. Orphan removal will be an explicit application-level cleanup, decided once the multi-user model exists.

## Domain model (FRBR-based)

The catalog follows the library model FRBR (*Functional Requirements for Bibliographic Records*):

- **Work**: the abstract creation (*Dom Casmurro*).
- **Expression**: one specific realization of a Work. Examples are Machado's original Portuguese text, a particular English translation, an abridgement or an audiobook narration. Translation-level data lives here: the language, the translated title, and the translator, abridger and narrator. Because of that, a translation reprinted by several publishers is recorded once and reused.
- **Manifestation**: a concrete publication or edition, such as a given publisher's 2019 paperback. It holds the publication date, format and identifiers such as the ISBN. Publishers are Agents linked through the `publisher` role (MARC `pbl`) on `ManifestationContribution`, so self-publishing (a person as publisher) needs nothing special. Places of publication belong to each publisher contribution, not to the Manifestation, as in RDA: "London: Penguin; New York: Viking" is two contributions with one country each, and "Oxford; New York: Oxford University Press" is one contribution with two countries.
- **Document**: the actual file (PDF, EPUB…). It stands in for FRBR's "Item" and is deliberately agnostic: a user-created PDF has no Manifestation, so the edge is optional. A Document embodies at most one Manifestation, even when its file lists several ISBNs. `original_filename` keeps the name the file was uploaded with (immutable, optional); it lives on the Document, not on the File, because a shared File would otherwise carry another user's file name.
- **File**: the stored bytes behind a Document, with `size`, `media_type` (IANA, detected from the contents) and a unique `sha256` digest. Identical uploads share one File, so a Document holds the user-facing data (`description`, owner, Manifestation) and a File holds only the content. `path` is relative to the storage root and slash-separated. Every upload is first stored as `uncataloged/<UUIDv7>.<ext>`, and moved into the library layout once cataloged (see *Documents and storage*). When several Documents share a File (two users adding the same bytes by accident), the others only reference it; the digest stays fixed and checks integrity. The storage backend (local disk, S3…) is instance configuration, never a column.

Relations:

```
Work ─1:N─ Expression ─N:N─ Manifestation
Agent ─1:N─ WorkContribution ─N:1─ Work
Agent ─1:N─ ExpressionContribution ─N:1─ Expression
Agent ─1:N─ ManifestationContribution ─N:1─ Manifestation
Manifestation ─1:N─ ManifestationIdentifier   (unique on scheme + identifier, e.g. ISBN)
Manifestation ─1:N─ Document                  (optional on the Document side)
File ─1:N─ Document                           (required on the Document side)
Agent ─N:N─ Country                          (nationalities)
Agent ─N:N─ Country                          (residence_countries)
Agent ─N:1─ Country                          (begin_country, end_country)
Agent ─1:N─ AgentRelation ─N:1─ Agent           (source → target, typed)
Agent ─1:N─ AgentName                         (variant names)
Work ─N:1─ Country                            (origin_country)
ManifestationContribution ─N:N─ Country       (publication_countries; publisher role only)
User ─1:N─ Document                         (owner; optional on the Document side)
User ─1:1─ UserPassword
User ─1:1─ UserSettings
```

- An Expression realizes exactly one Work. Expression ↔ Manifestation is N:N because one edition can embody several expressions (omnibus or collected editions) and one expression is published in many editions.
- `Agent` (IFLA LRM) is anyone responsible for a work, expression or manifestation. `kind` follows the BIBFRAME agent classes: `person`, `family`, `organization`, `meeting` (a conference credited as author, as in proceedings) and `jurisdiction` (a government, as the author of a law). Everything but `person` is an LRM "collective agent"; `organization` and `jurisdiction` map to MARC field 110, `meeting` to 111. Fields are kind-neutral, following LRM and MusicBrainz: `begin_date` / `end_date` (birth and death, or founding and dissolution), `begin_country` / `end_country`, and `description` (a biography or a history). Country relations are all optional and can be multi-valued where reality is: `nationalities` (citizenship, or the country an organization is associated with) and `residence_countries` (where a person lived, or an organization's headquarters; RDA "place of residence, etc.", not a "current" country, which would go stale). International organizations simply have no nationality.
- `gender` is optional and only meaningful for `kind = person`. It follows ISO/IEC 5218: `male` (1) and `female` (2); not known (0) is unset, and not applicable (9) is any non-person kind. The frontend uses it to inflect labels such as "irmão" / "irmã"; it must fall back to neutral wording when unset.
- `AgentRelation` links two Agents, read as "<source> <type> <target>". Bibliographic and institutional types come from the RDA Registry agent elements (pseudonyms via `alternate_identity_of`, imprints via `hierarchical_subordinate_of`, `predecessor_of`, `member_of`, `employee_of`, `founder_of`, `related_to`). Kinship comes from GEDCOM X (`parent_of`, `spouse_of`) plus an explicit `sibling_of`, because the shared parents are usually not cataloged. Integrity: an agent cannot relate to itself (CHECK `source_id <> target_id`); symmetric types are stored once in canonical order (the hook swaps source and target so `source_id < target_id`, and a CHECK enforces it), so "B sibling_of A" after "A sibling_of B" is rejected by the unique index; for directed types the hook rejects the reverse ("A parent_of B" when "B parent_of A" exists). Longer cycles (A parent_of B parent_of C parent_of A) are not checked. Source, target and type are immutable. Query symmetric types in both directions. Optional EDTF `begin_date` / `end_date` cover marriages and memberships.
- Names and titles follow RDA / MARC 21 elements:
  - `Agent`: `name` (preferred name, natural order), `sort_name` (inverted, "Tolkien, J. R. R.", MARC 100 $a), `fuller_name` (MARC 100 $q).
  - `AgentName`: variant names (MARC 4XX) with an optional BCP 47 language tag that also expresses transliteration (`ru-Latn`). Pseudonyms are separate Agents linked by `alternate_identity_of`, not variant names.
  - `Work`: `title` (preferred title, MARC 130/240) and `sort_title`. `Expression`: `title` (e.g. a translated title) and `sort_title`.
  - `Manifestation`: the title page (MARC 245) as `title` ($a), `subtitle` ($b), `part_number` ($n), `part_name` ($p), plus `sort_title` and `edition_statement` (MARC 250).
  - `sort_title` / `sort_name` hold the form without leading articles or in inverted order; when unset, sort by `title` / `name`.
  - Contributions carry `credited_as` (the name as printed, RDA statement of responsibility) and `position` (credit order, ONIX SequenceNumber).
- Agents with no contributions are legitimate (relatives, and later the subjects of works). Orphan cleanup must therefore consider contributions, relations and any future subject links, not contributions alone.
- Every kind of contributor is an Agent. A role attaches to the level it affects:
  - **Work**: creating the content. Roles: author, adapter, and illustrator, artist or colorist when the images are part of the creation (comics, picture books).
  - **Expression**: realizing a specific text. Roles: translator, editor of the text, abridger, annotator, narrator.
  - **Manifestation**: producing one edition. Roles: publisher, preface, introduction and afterword writers, compiler, cover and book designer, and illustrator of that edition only.
- `role` enums (`catalog.WorkRole`, `catalog.ExpressionRole`, `catalog.ManifestationRole` in `internal/domain/catalog`) follow the Library of Congress **MARC Code List for Relators**: the full term in snake_case, with the MARC code in a comment. Add new roles from that list. Use `contributor` (ctb) when the role is unknown and `other` (oth) for a known role that is not in the list.
- `role_description` is free text for detail, mainly with `other`. It defaults to `""` instead of being nullable because it is part of the unique index `(agent_id, <target>_id, role, role_description, relator_code)`, and NULLs would bypass that uniqueness.
- Cataloging turns each role a file declares into a contribution:
  - `internal/domain/catalog` holds the full MARC relator list in memory (`IsRelatorCode`, `ParseRelator`, which also reads terms and withdrawn codes), maps each role to its code (`WorkRole.RelatorCode`…) and places each code with `CreditFor`, which applies the two rules below.
  - Codes whose level the code alone cannot tell (`ill`, `art`, `pht`, `clr`, `ctb` and `oth`) go to the Work when the file lists the agent as a Dublin Core `creator`, and to the Manifestation when it lists them as a `contributor`.
  - `edt` goes to the Expression (`editor`) when the file lists any author, and to the Manifestation as `editor_of_compilation` (edc) when it lists none, because files mark an anthology's compiler as `edt`.
  - A valid MARC code that is not a role of the level becomes `contributor`, at the level given by the creator/contributor rule, with the code kept in `relator_code`. `relator_code` is a column of every `*Contribution`, validated against the in-memory list, set only for such codes, defaulting to `""` and part of the unique index, so two unknown codes of one agent do not collide. `role_description` stays free text for people, never filled from files.
- `Country` is reference data from ISO 3166-1, and its primary key is the alpha-2 code (`BR`) rather than a UUID. An agent's nationalities are an N:N edge to it, which covers multiple citizenship. Every other country-valued attribute is an edge to `Country` too, never a string. Localized country names and demonyms ("brasileiro") are not stored; they come from CLDR on the frontend. The table needs seeding (no seed mechanism exists yet).

## Documents and storage

- `POST /documents` takes a multipart form with `file` (required), `description` and `visibility` (optional). The media type is detected from the bytes with `github.com/gabriel-vasile/mimetype`, never from the declared `Content-Type` or the extension; only EPUB and PDF are accepted, anything else is `415`. Bodies over `LUM_MAX_UPLOAD_SIZE` are rejected by the `limitBody` middleware, because Huma never applies `MaxBodyBytes` to multipart forms.
- The upload's SHA-256 is looked up first. If a File with that digest exists, the new Document reuses it and nothing is written to disk; otherwise the bytes are stored and a File is created.
- `documents.StorageService` (`Store(ctx, path, content)` / `Open(ctx, path)` / `Link(ctx, path, newPath)` / `Delete(ctx, path)`) is the storage contract, addressed by slash-separated paths, so the domain never depends on how a backend lays out its bytes. `Open` returns an `io.ReadSeekCloser`, so downloads answer range requests, and fails with `fs.ErrNotExist` for a missing path. `Link` stores what is at a path under another as well, never overwriting (`fs.ErrExist`), as a hard link on local disk (a copy where the file system has none); a move is a `Link` followed by a `Delete`. `Delete` also removes the directories it leaves empty. The local implementation (`internal/infra/documents/filesystem`) is rooted at `LUM_DATA_DIR` through `os.Root`, so no path can escape it. `Store` never overwrites (`fs.ErrExist` when the path is taken) and writes to a temporary file that is renamed into place, so a partial write never appears under the final name.
- The disk is not part of the database transaction: once the bytes are stored, `CreateDocument` registers their deletion with `uow.OnRollback`, so an upload that does not commit leaves no file behind.
- The library layout (`internal/application/documents/library.go`): after cataloging, `CreateDocument` calls `documents.Arrange`, which places a File where `LUM_LIBRARY_TEMPLATE` says, from the catalog of its oldest cataloged Document, and the metadata worker calls `documents.ArrangeFilesOfWorks` after `Enrich`, for every edition of the Works it may have changed. Folders use the agent's `name`, not `sort_name`, because its commas trip shell scripts and some sync tools. The template (`documents.PathTemplate`, parsed by `documents.ParsePathTemplate`, which `config.Load` calls) is a domain value: `Render` fills `documents.PathValues` in and drops the separators around empty fields; the application builds the values (`pathValuesOf`) and makes each segment safe for file systems. `{author}` is the Work's first author by `position`; without one, the edition's `editor_of_compilation`, else `Various`; for an omnibus of several Works, `{work}` is the Manifestation's title. A file missing from storage is logged and left alone, so it never fails an upload or a job. A path another File holds, or one already on disk, gets the next number (`(2)`, `(3)`…), and a file already at its place or one of its numbers is never renamed. The move links the new path (removed by `uow.OnRollback`), updates `File.path` and deletes the old one with `uow.OnCommit`. `LUM_LIBRARY_LAYOUT` (`documents.LibraryLayout`) is `organized` by default, `fixed` moves only files still under `uncataloged/`, and `flat` turns arranging off; both settings travel together as `documents.LibrarySettings`. At boot, unless the layout is `flat`, `main` enqueues `workers.LibraryArrangementArgs`, whose worker arranges every File in write units of 100, so a changed template or files stored before the layout reach their place without holding the API back; it is unique only while waiting or running, so every start schedules one.
- The API never exposes `File.path`.
- `GET /documents/{document_id}/file/download` sends the whole file. Whether a viewer may is `sharing.DownloadPolicy.Permits` (`LUM_DOCUMENT_DOWNLOAD` and the Document's `downloadable`, which takes the owner's `UserSettings.default_document_downloadable`, `true` by default); `DocumentDto.can_download` carries the answer for the viewer, and a refusal is `403`. The operation opens the file in its read unit (closing it through `uow.OnRollback` when the unit fails) and returns a `func(huma.Context)` body, so the bytes go out after the commit, through `http.ServeContent` (ranges, `If-None-Match`, `If-Range`) with the SHA-256 as a strong ETag and `Cache-Control: private, no-cache`. `Content-Disposition` is `attachment`, named by `documents.DownloadName` ("Title - Author & Author" from the catalog, else the upload's name, else the id), in UTF-8 (RFC 8187) with an ASCII fallback. Readers must never get the raw file by range: when downloads are forbidden that would hand them the file anyway, so reading goes through per-part endpoints (see the roadmap).
- The uploader owns the Document (`owner_id`). `visibility` (`sharing.Visibility`) is `private` (the owner alone) or `public` (every user of the instance, never anonymous visitors); an upload that does not choose takes the owner's `UserSettings.default_document_visibility`, `private` by default. The administrator gets no exception, and a Document without an owner (uploaded before accounts were required, or whose owner was deleted) is seen by no one. Only the owner changes a Document, through `PATCH /documents/{document_id}`.
- `documents.MetadataExtractor` reads a file's embedded metadata into `documents.Metadata`, a flat struct with the values as the file declares them (titles, subtitle, contributors with every role they declare and its scheme, sort name and whether the file lists them as Dublin Core `creator` or `contributor`, languages, publisher, date, identifiers, description). Normalization and mapping to entities happen later, never in the extractor. The EPUB implementation (`internal/infra/documents/metadata`) reads EPUB 2 (`opf:` attributes) and EPUB 3 (`<meta refines>`) in one extractor, because many files mix both. There is no PDF extractor yet. The upload (`catalog` in the documents handler) extracts an EPUB's metadata, cleans it with `Metadata.CleanAndFormat` and passes it, with the transaction's client, to `Catalog` (`internal/application/documents`), which links the Document to a Manifestation (see the matching rules below). A Manifestation found by identifier is reused as it is, and the Work, Expression or Agent a file matches is never changed: only new records get the file's data.
- `Metadata.CleanAndFormat` normalizes what the extractor read:
  - Only roles with the EPUB 3 scheme `marc:relators`, or with no scheme (EPUB 2 `opf:role` is always MARC), are read, as a code or as its term written out (`Author`), through `catalog.ParseRelator`. A role in another scheme (such as ONIX List 17), or one that is no relator, counts as undeclared, and a contributor with no role left is the author (`aut`) when listed as a Dublin Core `creator` and an unspecified contributor (`ctb`) otherwise. Every role is kept, since one person can be both `aut` and `ill`, and each will become its own contribution.
  - The same name, compared with `catalog.MatchKey`, is kept once per Dublin Core element, with its roles merged.
  - Contributors named after software that registers itself in the files it writes (calibre, Sigil…) are dropped whatever their role, because a program is no LRM Agent and it made the file, not the edition. A `bkp` (book producer) that is a person or a company stays.
  - Placeholders programs write when they lack a value ("Unknown", "Untitled", "Anonymous", "Desconhecido", "Sem título"…) are dropped from titles, the subtitle, the publisher and contributor names, so they never become Agents or titles and stay empty for external sources. "Anonymous" is one of them because RDA records no creator for an anonymous work.
- Cataloging from external sources:
  - The upload catalogs from the file alone, because that is local and fast, and the Document appears cataloged at once. External sources fill in the rest afterwards, in a background job, since they are slow, fail and rate-limit, and no transaction may stay open across them.
  - The job queue is [River](https://riverqueue.com) on its SQLite driver (`riversqlite`). `CreateDocument` enqueues a `workers.MetadataLookupArgs{ManifestationId}` job through `workers.EnqueueMetadataLookup`, an insert-only River client on the API's pool that inserts in the unit of work's transaction (`uow.Transaction(ctx)`), so a Document and its job commit together. A Manifestation is looked up once (unique by args). River's own migrations run at boot through `database.MigrateJobs` (`rivermigrate`), after `database.Migrate`. The working River client has a pool of its own with one connection, as the driver advises, and runs the `library` queue and, when a metadata source is enabled, the `metadata` queue, each one job at a time, so arrangements never race over paths and lum never floods a source. On `SIGINT` or `SIGTERM`, `main` stops the HTTP server and River, giving open requests and running jobs 30 seconds; River retries jobs cut short.
  - Workers live in `cmd/lum/workers`. `MetadataLookupWorker` builds the query in a read unit (`appdocuments.LookupQuery`), asks the sources outside any transaction, and applies the answer in a write unit (`appdocuments.Enrich`). It cancels the job (`river.JobCancel`) when no source knows the publication (`documents.ErrNotFound`), lets River retry any other failure, and skips a Manifestation deleted meanwhile. River's types never reach the domain or the application.
  - Each source is a `documents.MetadataSource` (`Lookup(ctx, documents.MetadataQuery)`), an adapter in `internal/infra` so sources can be combined or replaced; `LUM_METADATA_SOURCES` lists them in order of preference, each filling only what the ones before it left empty. A query sends only the ISBN, or the title and first author when there is none; without an ISBN a source finds a Work, not an edition, so it answers with Work-level data only (`OriginDate`, `WorkDescription`, authors).
  - Open Library (`internal/infra/documents/openlibrary`) reads `/isbn/{isbn}.json`, then the edition's work and authors, or `/search.json` by title and author. It turns its free-text dates into EDTF, keeps the MARC language codes it returns for `CleanAndFormat` to canonicalize, adds the edition's `open_library` id, and identifies itself as `lum/<version>`.
  - `Enrich` cleans the answer with `Metadata.CleanAndFormat` and only fills what is still empty: the Manifestation's subtitle, description and publication date, identifiers no other Manifestation carries, a publisher when it has none; the Expression's language when it is `und`; the Work's origin date, description, and authors when it has none. It never overwrites what the file or a person set, so a retried job changes nothing, and it leaves the Expression and Work of an omnibus edition alone. Letting each user choose another precedence comes later.
- How `Catalog` recognizes what is already cataloged. Each rule prefers a duplicate, which a person can merge, over a wrong merge, which spreads to everything linked to it:
  - **Manifestation**: by ISBN, then by the other standard identifiers `identifiers.Scheme` knows (such as DOI). A file with none gets a new Manifestation; the program UUIDs files carry are no identifier, since every conversion makes a new one. Title, publisher and date are never compared.
  - **Agent**: by the `catalog.MatchKey` (case, diacritics and punctuation folded) of the file's name or sort name, against an Agent's `name`, its `sort_name` and its `AgentName` variants; homonyms resolve to the oldest Agent. The name as printed goes to `credited_as` when it differs from the Agent's. A publisher becomes an `organization`, everyone else a `person`. Anything else is a new Agent. Similar names are never merged automatically, and telling homonyms apart is left to external sources.
  - **Work**: same normalized title and at least one author in common. A translation under another title, and a file with no author, get a new Work.
  - **Expression**: same Work, same language and the same set of Expression-level contributors (translator, editor, abridger…). A file with no language gets a new Expression.
  - Contributions are numbered in the file's order (`position`), an agent with several roles at one level keeping one position, and the same agent in the same role is credited once.
  - A description longer than its column is cut, so a long blurb never fails the upload.

## Users and authentication

- `User` is the account: `username` (login), `name` (real name) and `bio`. Keep it lean. `role` (`auth.Role`) is `admin` or `member`: the first account of an instance is the administrator, whatever `LUM_REGISTRATION` says, and `users.Register` counts accounts in the write unit so two first registrations cannot both win. Preferences belong to `UserSettings` (1:1, cascaded), not to `User`: today `default_document_visibility`, `default_document_downloadable` and `profile_visibility` (the latter applies only under `LUM_USER_VISIBILITY=user_choice`). A user without a row has every default (`users.Settings`), and `users.UpdateSettings` creates it on first change. There is no email for now.
- `username` is normalized by a hook with the PRECIS **UsernameCaseMapped** profile (RFC 8265): NFC, width mapping and lowercasing, so `Machado` and `machado` collide in the unique index. Spaces and other disallowed characters are rejected.
- `name` is the person's real name as one free-form field in natural order, following the W3C guidance on personal names (no given/family split). A hook normalizes it with the PRECIS **Nickname** profile (RFC 8266), which trims and collapses spaces.
- Credentials live outside `User`, one entity per kind, so login methods can be added (OpenID Connect, passkeys) without touching the account. `UserPassword` (one per user) stores only the hash, marked `Sensitive()`, and its `updated_at` is the last password change.
- Planned, for when the login service is written: hash with **Argon2id** (RFC 9106) with the OWASP minimum parameters (19 MiB, t=2, p=1), a random 16-byte salt and the **PHC string format**, which carries the parameters. After a successful login, rehash when the stored parameters are older than the current ones. Normalize the password with PRECIS **OpaqueString** before hashing and apply the NIST SP 800-63B policy: at least 15 characters (8 once MFA exists), up to 256, no composition rules. Hashing happens in the API layer, never in an Ent hook, because Ent should never see the plain password.

## International standards

**Project rule: prefer international standards over ad-hoc designs.** Before modeling a field, an identifier, a vocabulary or an API behavior, check whether a standard below already covers it, and follow it. Store the standard's codes and values (not localized labels) and let the frontend translate them. When adopting a new standard, add it to this list.

Status: **adopted** means the codebase already follows it. **planned** means it is the standard to use when that part of the system is built or the field is touched next.

### Bibliographic models and metadata

| Standard | Status | What it is and how it applies |
|---|---|---|
| **FRBR** (IFLA, 1998) | adopted | Conceptual model of bibliographic records: Work (abstract creation) → Expression (a specific text, such as a translation) → Manifestation (a publication/edition) → Item (a single copy). Our entities map to Work, Expression, Manifestation and Document (= Item). |
| **IFLA LRM** (Library Reference Model, 2017) | adopted | Successor to FRBR that consolidates FRBR, FRAD (authority data) and FRSAD (subject data). It keeps Work/Expression/Manifestation/Item and adds Agent (Person / Collective Agent), Nomen, Place and Time-span. Our `Agent` (with `kind`) corresponds to LRM's Agent and its Person / Collective Agent subclasses. Consult it when modeling agents, places or dates. |
| **MARC 21** (Library of Congress; record format ISO 2709) | reference | The machine-readable cataloging format used by libraries worldwide. Relevant when importing from or exporting to library catalogs (Z39.50/SRU, OCLC). |
| **MARC Code List for Relators** (Library of Congress) | adopted | Controlled vocabulary of ~270 three-letter codes for a person's role in a resource (`aut` author, `trl` translator, `edt` editor, `ill` illustrator, `ctb` contributor, `oth` other…). It is the source of the `role` enums on the `*Contribution` entities (the full term is in snake_case, the code is in a comment). EPUB and Dublin Core use the same codes. |
| **RDA** (Resource Description and Access) | adopted | The cataloging rules that replaced AACR2, built on FRBR/LRM. They define *how* to transcribe titles, statements of responsibility, edition statements and so on. Consult them for title, subtitle and edition-statement semantics. |
| **BIBFRAME** (Library of Congress) | adopted | Linked-data (RDF) successor to MARC, with a Work → Instance → Item model. A likely export format if lum ever publishes linked data. Its agent classes (Person, Family, Organization, Meeting, Jurisdiction) are the values of `Agent.kind`. Its `bf:Contribution` (agent + role from MARC relators) is the same pattern as our `*Contribution` entities. |
| **Dublin Core** (ISO 15836; DCMI Metadata Terms) | adopted | 15 core elements (title, creator, contributor, publisher, date, language, identifier, subject, description, format, type, rights, source, relation, coverage), plus the extended DCMI terms. EPUB's package metadata is Dublin Core; the EPUB extractor reads it into `documents.Metadata`. |
| **ONIX for Books** (EDItEUR) | reference | XML standard publishers and retailers use to exchange product metadata (titles, contributors, prices, territories). It has its own code lists (e.g. List 17 for contributor roles, which map to MARC relators). Relevant if lum imports publisher or retailer feeds. |
| **schema.org** (`Book`, `CreativeWork`, `Person`) | planned | Vocabulary for structured data on web pages (JSON-LD). Its `Book` type has `workExample` / `exampleOfWork`, mirroring Work ↔ Manifestation. Use it for the frontend's embedded metadata. |

### Identifiers

| Standard | Status | What it is and how it applies |
|---|---|---|
| **UUID** (RFC 9562) | adopted | 128-bit identifiers. All primary keys are UUIDv7, which is time-ordered and therefore index-friendly. Use `uuid.NewV7()`. |
| **ISBN** (ISO 2108) | adopted | International Standard Book Number. It identifies a **Manifestation** (and each format separately: hardcover, paperback and EPUB get different ISBNs), never a Work. It has 13 digits since 2007 (prefix 978/979, check digit computed mod 10 with weights 1 and 3). Legacy ISBN-10 uses a mod-11 check digit, where `X` means 10. A `ManifestationIdentifier` hook validates the check digit and normalizes to ISBN-13 without hyphens (ISBN-10 is converted), so the unique index catches the same ISBN typed differently. The rule is `identifiers.NormalizeISBN` (`internal/domain/identifiers`); queries call it too. |
| **GTIN / EAN-13** (GS1) | reference | Retail barcode standard. An ISBN-13 *is* a GTIN-13 with prefix 978/979, so a scanned book barcode is the ISBN. |
| **ISSN** (ISO 3297) | adopted | Identifies serials (magazines, journals, series). It uses 8 digits with a mod-11 check digit. Relevant if series or periodicals are modeled. Validated and normalized to `NNNN-NNNC` by the `ManifestationIdentifier` hook, through `identifiers.NormalizeISSN`. |
| **ISNI** (ISO 27729) | planned | International Standard Name Identifier, 16 digits, for public identities of persons and organizations. It is the standard identifier for an **Agent**, publishers included. |
| **ORCID** | reference | ISNI-compatible identifier for researchers and authors of scholarly works. |
| **VIAF** (OCLC) | reference | Virtual International Authority File, which clusters national library authority records for a person or work. Useful to deduplicate Agents. |
| **ISTC** (ISO 21047) | reference | International Standard Text Code, designed to identify textual **Works**. Adoption is low, so in practice Works are identified by catalog IDs (OCLC Work ID, Open Library work ID, Wikidata QID). |
| **DOI** (ISO 26324) | reference | Digital Object Identifier, a persistent identifier for scholarly articles, books and chapters. Store it as a `ManifestationIdentifier` when present. |

`ManifestationIdentifier.scheme` is the `identifiers.Scheme` enum: standard schemes (`isbn`, `issn`, `doi`, `lccn`, `oclc`) and provider-specific IDs (`asin`, `google_books`, `open_library`, `goodreads`). Add new schemes to it rather than storing free text, and give a scheme with a standard form its rule in `Scheme.Normalize`.

### Languages, places, dates and text

| Standard | Status | What it is and how it applies |
|---|---|---|
| **BCP 47** (RFC 5646) | adopted | Language tags such as `pt-BR`, `en`, `zh-Hant` and `sr-Latn`, combining the language (ISO 639), the script (ISO 15924) and the region (ISO 3166 / UN M.49). It is the format for `Manifestation.language`, `Work.original_language` and any user locale. EPUB, HTML and HTTP `Accept-Language` all use it. Language fields are plain strings, not a table, because tags are compositional. `validateLanguageTag` (in `ent/schema/language.go`) accepts only canonical tags, so canonicalize input with `golang.org/x/text/language` before saving. Use `und` for an undetermined language. |
| **ISO 639** (639-1 two-letter, 639-2 and 639-3 three-letter) | reference | Language codes, the base subtags of BCP 47. Note that MARC uses ISO 639-2/B (bibliographic, e.g. `ger`, `fre`), while BCP 47 uses 639-1 when one exists (`de`, `fr`). Convert when importing MARC data. |
| **ISO 15924** | reference | Four-letter script codes (`Latn`, `Cyrl`, `Hans`, `Hant`, `Arab`). Relevant for transliterated titles and names. |
| **ISO 3166-1** | adopted | Country codes: alpha-2 (`BR`), alpha-3 (`BRA`) and numeric. The `Country` entity is keyed by alpha-2. Any other country field should reference `Country` as well. |
| **ISO 8601** | planned | Date and time format (`2026-10-19`, `2026-10-19T14:30:00Z`). Use it in every serialized date. Bibliographic dates are often partial (just a year), and ISO 8601 allows reduced precision (`1954`, `1954-07`). |
| **EDTF** (Extended Date/Time Format; ISO 8601-2) | adopted | An ISO 8601 extension for uncertain and approximate dates: `1564?` (uncertain), `1564~` (approximate), `156X` (unspecified digit), intervals such as `1564/1616`. It fits historical persons' birth and death dates and old publication dates better than `time.Time`. Validated by `validateEDTF` using `github.com/sfomuseum/go-edtf` (levels 0–2). Declared with `EDTFDateMixin`, which also maintains a sortable `<name>_sort` column. |
| **RFC 3339** | adopted | The ISO 8601 profile for internet timestamps. Use it for API timestamps (`created_at`, `updated_at`). |
| **Unicode / UTF-8** (RFC 3629) | adopted | All text is UTF-8. |
| **Unicode Normalization** (UAX #15) | planned | Normalize stored and searched text to NFC so that a precomposed character (`é`) and its decomposed form (`e` + combining accent) compare as equal. Search keys can additionally fold case and diacritics. |
| **Unicode Collation Algorithm** (UTS #10) and **CLDR** | planned | Locale-aware sorting of titles and names. Byte order sorts `Á` after `Z`. Use `golang.org/x/text/collate` rather than plain string comparison. |

### File formats and reading

| Standard | Status | What it is and how it applies |
|---|---|---|
| **EPUB 3** (W3C Recommendation EPUB 3.3; EPUB 3.0.1 is ISO/IEC 23736) | adopted | The open e-book format: a ZIP archive containing XHTML/CSS content, a package document (OPF) with Dublin Core metadata, a spine (reading order) and a navigation document. Metadata such as `dc:creator` plus a `role` refinement using MARC relators maps directly onto our model. |
| **EPUB CFI** (Canonical Fragment Identifier) | planned | Standard syntax for pointing at a location inside an EPUB (e.g. `epubcfi(/6/4!/4/10/2:3)`). Use it to store reading progress, bookmarks and highlight positions. |
| **EPUB Accessibility 1.1** (with WCAG 2.x) | reference | Accessibility conformance and metadata for EPUBs (`schema:accessMode`, `accessibilityFeature`…). Surface this metadata to users who need it. |
| **PDF** (ISO 32000-2) and **PDF/A** (ISO 19005) | planned | The PDF format. PDF/A is its archival subset with embedded fonts and no external dependencies. Document metadata lives in the info dictionary and in XMP. |
| **XMP** (ISO 16684) | reference | Extensible Metadata Platform, the RDF-based metadata embedded in PDFs and images. It carries Dublin Core fields, so the same import mapping applies. |
| **IANA Media Types** (RFC 6838) | adopted | Identify a Document's format by media type (`application/epub+zip`, `application/pdf`) rather than by file extension. Detect it from the file's contents (`mimetype` on upload); it is stored in `File.media_type`. |
| **W3C Web Annotation Data Model** | planned | Standard JSON-LD model for annotations: a body (a note) plus a target (a resource plus a selector, which can be an EPUB CFI or a text quote). Use it for highlights and notes. |
| **Readium LCP** (Licensed Content Protection; ISO/IEC 23078) | planned | The open DRM for EPUB and PDF, read by Thorium and other LCP readers. lum will only produce LCP-protected downloads: obtaining the EDRLab production certificate and setting up the readers is the instance administrator's responsibility, never lum's. |
| **OPDS** (Open Publication Distribution System; 1.2 is Atom/XML, 2.0 is JSON) | planned | Catalog feed format that e-reader apps (KOReader, Thorium, Moon+ Reader…) use to browse and download books from a library server. Exposing an OPDS feed makes lum usable from existing readers. |

### Subject classification

| Standard | Status | What it is and how it applies |
|---|---|---|
| **Thema** (EDItEUR) | planned | International, multilingual subject classification for the book trade. It is the preferred scheme for genres and subjects. |
| **UDC** (Universal Decimal Classification, CDU in Portuguese) | reference | Library classification widely used in Europe and Brazil. |
| **DDC** (Dewey Decimal Classification, OCLC) | reference | The most widely used library classification. It is proprietary and licensed by OCLC, so store the codes only if imported. |
| **LCC** (Library of Congress Classification) | reference | Classification used by US academic libraries. |
| **BISAC** (BISG) | reference | US/North American book-trade subject codes. Thema has official mappings to it. |

### Web API

| Standard | Status | What it is and how it applies |
|---|---|---|
| **HTTP Semantics** (RFC 9110) | adopted | Methods, status codes, conditional requests (`ETag`, `If-Match`) and content negotiation. Use correct status codes and conditional requests for concurrent edits. |
| **OpenAPI 3.1** and **JSON Schema** (2020-12) | adopted | Huma generates the OpenAPI document and JSON Schemas from the Go handler types. Keep request and response structs well documented, because they *are* the API spec. |
| **Problem Details for HTTP APIs** (RFC 9457) | adopted | Standard error body (`application/problem+json` with `type`, `title`, `status`, `detail`). Huma emits it by default, so return Huma errors (`huma.Error404NotFound`…) rather than custom error shapes. |
| **Bearer Token Usage** (RFC 6750) | adopted | How the JWT travels: `Authorization: Bearer <token>`, with a `WWW-Authenticate: Bearer realm="lum"` challenge on every `401` (plus `error="invalid_token"` when a token was sent but refused). |
| **OAuth 2.0** (RFC 6749) and **OpenID Connect** | planned | The authorization and authentication standards for the multi-user system. OIDC also enables login through external identity providers. |
| **PRECIS** (RFC 8264; profiles RFC 8265 and RFC 8266) | adopted | Framework for preparing and comparing internationalized strings. `UsernameCaseMapped` normalizes `User.username`, `Nickname` normalizes `User.name`, and `OpaqueString` is the profile to normalize passwords before hashing. Implemented by `golang.org/x/text/secure/precis`. |
| **Argon2** (RFC 9106) and the **PHC string format** | planned | Argon2id is the password hashing function (memory-hard, OWASP's first choice; bcrypt truncates at 72 bytes). Hashes are stored as `$argon2id$v=19$m=…,t=…,p=…$salt$hash`, so the cost can be raised later. |
| **NIST SP 800-63B** (Digital Identity Guidelines, Authentication) | planned | Password policy: length over composition rules, a 15-character minimum for single-factor passwords, at least 64 accepted, Unicode normalization before hashing. Checking against breached-password lists is planned. |
| **WebAuthn** (W3C) / **FIDO2** passkeys | planned | Phishing-resistant login. It would be another credential entity next to `UserPassword`. |
