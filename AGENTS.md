# AGENTS.md

This file provides guidance to coding agents working with code in this repository.

## Project

lum is a multi-user library manager written in Go: an HTTP API built with [Huma v2](https://huma.rocks) on `net/http`, persisted with [Ent](https://entgo.io) on SQLite, with background jobs on River and a SvelteKit web interface in `web/` that the same binary serves. `desktop/` holds the desktop app, a Tauri shell around that interface. The full list of endpoints and of what the tests cover is in `cmd/lum/AGENTS.md`.

Every behavior a user could reasonably want another way is configurable, but ships with a default good enough that an ordinary user never has to touch it. When a behavior is decided, pick that default first, and add the setting that changes it to the roadmap when it is not built at once.

Design every feature for the largest library in the world: millions of Documents, thousands of users, authors and shelves, a shelf holding a hundred thousand books. Every list the API answers is paged and filtered in the database, never gathered whole, and every count, sort and search happens there too. The interface never loads a whole collection to choose from it, check something against it or show it: it pages, searches on the server as the user types, and asks lum only about what is on the screen (which of these twenty documents are on this shelf, not every document the shelf holds). A choice among a set that grows with the library (documents, authors, shelves, users) is a search, never a list of every option. Check each change against that library before calling it done.

[DESIGN.md](DESIGN.md) holds the design rules, numbered `R1`, `R2`…, that every screen and theme follows. Read it before changing anything the user sees, and name in the pull request the rules the change applies. When a decision adds or changes a rule, change DESIGN.md in the same pull request, keeping every number, and add to the roadmap what the rule asks for that is not built yet, citing the rule.

[ROADMAP.md](ROADMAP.md) lists what will be done, one line per item, with no explanations. [ARCHITECTURE.md](ARCHITECTURE.md) describes only what is implemented, with two exceptions: its Reader section also records the reader's decisions and the reading research behind them, ahead of the implementation, because that research guides every layout decision; and its Accessibility section records the accessibility target and the rules every screen and component is built against, ahead of the implementation, for the same reason.

After every code change, reread ARCHITECTURE.md and ROADMAP.md and bring them in line with the code:

- Update ARCHITECTURE.md wherever the change adds, alters or removes something it describes, and update this file, or the nested `AGENTS.md` or skill that holds it, when the change affects a convention.
- When the change ships a roadmap item, check it (`- [x]`) instead of removing it. Remove an entry only when it is dropped for good and will never be implemented.

## Where the conventions live

This file holds what applies to every change. The rest lives in an `AGENTS.md` inside the directory it concerns, and in skills under `.agents/skills/`, so an agent reads it only when it works there. Agents that load nested `AGENTS.md` files on their own will find them as they open files; if yours does not, read the one for a directory before changing anything under it.

| File | What it holds |
|---|---|
| `cmd/lum/AGENTS.md` | Every endpoint of the API and what the unit tests cover; the unit of work: transactions, route helpers, authentication, visibility answers and error mapping in handlers. |
| `internal/AGENTS.md` | Which package goes in `internal/domain`, `internal/application` and `internal/infra`. |
| `internal/domain/AGENTS.md` | The FRBR / LRM catalog (Work, Expression, Manifestation, Document, File, Agents, roles, cataloging) and every international standard lum follows or plans to. |
| `internal/application/documents/AGENTS.md` | Uploads, storage, library layout, downloads, publications, EPUB and PDF, readings, annotations, metadata and external sources. |
| `internal/application/users/AGENTS.md` | Accounts, settings, usernames and names, credentials and password hashing. |
| `internal/infra/config/AGENTS.md` | Settings: file, environment, precedence, locking, the table of every variable, and how to add one. |
| `ent/AGENTS.md` | What to edit under `ent/`, schema conventions, hooks, dates and times, deletion rules. |
| `web/AGENTS.md` | The web interface: SPA, API client, queries, reader, annotations, Markdown, imports, messages, routes. |
| `desktop/AGENTS.md` | The desktop app: what the Tauri shell does and leaves to lum, its security rules and its tests. |
| `nix/AGENTS.md` | The flake's shells and packages, the NixOS module and its VM test. |
| `.agents/skills/change-schema/SKILL.md` | The steps after changing `ent/schema/` or `go.mod`: generate, vendor, migrate. |
| `.agents/skills/release/SKILL.md` | Branches, versions, CI and the release workflow. |
| `DESIGN.md` | The design rules every screen and theme follows, numbered to be cited in pull requests. |

The skills follow the open [Agent Skills](https://agentskills.io) format. `.claude/skills/` only links to them, for Claude Code, which does not read `.agents/skills/`; `.gemini/settings.json` only tells Gemini CLI to read `AGENTS.md`. Keep every instruction in the neutral files.

**Project rule: prefer international standards over ad-hoc designs.** Before modeling a field, an identifier, a vocabulary or an API behavior, check whether a standard in `internal/domain/AGENTS.md` already covers it, and follow it. Store the standard's codes and values (not localized labels) and let the frontend translate them. When adopting a new standard, add it to that list.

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

`internal/` holds exactly three top-level directories, one per DDD layer (`domain`, `application`, `infra`). Never create another directory directly under `internal/`; `internal/AGENTS.md` says what goes in each.

## Environment and commands

The dev environment is a Nix flake loaded through direnv (`use flake`); `nix/AGENTS.md` describes its shells and packages.

```bash
go run ./cmd/lum                  # start the API (needs LUM_JWT_SECRET, see `internal/infra/config/AGENTS.md`)
go build ./...
go vet ./...
go test ./...
.github/scripts/coverage.sh       # run the tests and measure the coverage (--require fails below the minimum)
go generate ./ent                 # regenerate Ent code after editing ent/schema/*
go run ./cmd/migrations <name>    # write the migration for a schema change, e.g. add_series
go test ./cmd/lum -run TestTheInterfaceKnowsTheAPI -update   # rewrite the interface's copy of the OpenAPI document after changing an operation
go run -mod=mod entgo.io/ent/cmd/ent new <Name>   # scaffold a new schema
nix build .#lum                    # build the static lum binary, interface included, into result/
cd web && npm run dev              # serve the interface with live reload, sending /api to LUM_DEV_API (http://localhost:8080)
cd web && npm run check            # check the interface's types (npm run lint the formatting, npm run format fixes it)
cd web && npm test                 # run the interface's unit tests (Vitest)
desktop/e2e/run.sh                 # build the desktop app and run its end-to-end tests without a screen (in `nix develop .#desktop`)
cd web && npm run build            # write the interface to web/build/site, where go build embeds it
```

### Tests

Go tests use the standard library only (table-driven, no assertion library) and live next to the code they cover, in `<file>_test.go`, so unexported functions are tested directly. Run them with `go test ./...`, or `go test ./path/to/pkg -run TestName` for a single test. The interface's tests run on Vitest, as `web/AGENTS.md` describes.

- Every program's `main` only calls `run` with what it takes from the process (`os.Getenv`, `os.ReadFile`, `os.Args`, `os.Stdin`, a context) and exits with its error, so the tests call `run` and the whole program is covered. `run` returns errors instead of calling `log.Fatal`, and stops when its context ends.
- `.github/scripts/coverage.sh` measures the coverage of the hand-written code (every package under `cmd/` and `internal/`, not what Ent generates) across all the tests. The minimum is 90%, held by that script: CI fails every PR below it, and the release workflow checks the merged commit again before tagging. Cover a new behavior with tests in the same PR, error paths included.

### Branches

Work for a version gathers in `release/vX.Y.Z`, branched from `main`, through ordinary PRs; urgent fixes go in `hotfix/vX.Y.Z`. Never bump a version by hand: the branch name is the version. The `release` skill (`.agents/skills/release/SKILL.md`) has the whole flow.

## Code style

- **Clarity over comments.** Avoid writing code comments as much as you possibly can. Make the code explain itself through names, small functions and plain control flow. Before adding a comment, check whether a better name or a clearer structure would make it unnecessary.
- **Comments explain *why*, never *how*.** When a comment is truly needed, it records the reason behind a decision that the code cannot show on its own: a standard being followed, a constraint, or a non-obvious trade-off. Never write a comment that describes what the code does or how it works: if the code needs that, it is not clear enough, and adding a comment instead of fixing the design is sloppy design. Exported Go doc comments are the one other case, and they too state what the API promises and why, not how it is implemented. Keep comments short and true when the code changes, and never leave commented-out code, TODOs or notes about the change history. Struct tags such as Huma's `doc:` are not comments: they define the OpenAPI contract and stay.
- **`Id`, never `ID`**, in the identifiers we write (`DocumentId`, `GetDocumentById`, `ownerId`). Only the code Ent generates keeps `ID` (`OwnerID`, `document.ByID`).
- **Production code never knows tests exist.** Write code that is testable by design, for example by taking its dependencies as plain function parameters, but never shape it, name it or comment it around tests. Do not wrap parameters in a struct just to inject them; pass the functions directly.
- **Order functions and methods by call order, depth first.** A function comes right before the functions it calls, in the order it calls them, and each callee is followed by its own callees before the caller's next callee. If A calls B and D, and B calls C, the order in the file is A, B, C, D. A function called from several places goes after its first caller in that order.

## Examples and test data

In comments, documentation, examples and tests, use fictional names or historical figures (Machado de Assis, Ada Lovelace…), never real names of contributors, users or other living private people. This applies to usernames, account names and any personal data in fixtures as well.
