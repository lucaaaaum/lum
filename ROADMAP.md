# Roadmap

## Foundations

### Conventions

- [x] Unit of work (`uow.Manager`) with `read` / `write` routers and `toStatusError`.
- [x] DTOs and their entity constructors in `internal/application`.
- [x] `Id` instead of `ID` in hand-written identifiers.
- [x] Enums the domain needs (contribution roles, identifier schemes) in `internal/domain`, bound through `GoType`.
- [x] FK columns named `<edge>_id` (`country_begun_agents`, `country_ended_agents`, `file_documents`, `manifestation_documents`, `user_documents`, `work_expressions`, `manifestation_identifiers`, `country_origin_works`).

### Database

- [x] Versioned migrations (golang-migrate and Atlas) instead of `Schema.Create`.

### Configuration

- [x] TOML configuration file, with precedence default < file < environment.

### Tests

- [x] At least 90% code coverage of the hand-written code, required by CI on every pull request and before every release.

### Releases

- [x] CI on every PR: `nix build` and `go test ./...`.
- [x] Release rules check on PRs into `main` and `support/vN`.
- [x] Release workflow: version tag and binaries on merge.

## Documents

### Storage

- [x] Human-readable library layout (author / work / manifestation), built from the catalog.
- [x] Move the file and update `File.path` when catalog metadata changes, behind a setting (`LUM_LIBRARY_LAYOUT`).
- [x] Library path template, as a setting (`LUM_LIBRARY_TEMPLATE`).
- [x] Library layout and template in the TOML configuration file.
- [x] Library layout and template editable by the administrator through the API.
- [x] Library layout and template editable by the administrator through the interface.
- [ ] Name that stands for a missing author (`Various`), as a setting.
- [x] Arrange the files stored before the layout existed, under another template, or while it was `flat`, on every start.
- [ ] Arrange the files a catalog edit moves (agent renamed, title corrected), once catalog editing exists.
- [x] Endpoint to download a Document's file.
- [x] Download name (`Content-Disposition`) from the Document's own catalog data.
- [ ] Download name template, as a setting.
- [x] `LUM_DOCUMENT_DOWNLOAD` (`allowed`, `forbidden`, `owner_choice` by default) and a per-Document `downloadable` choice, the owner always allowed.
- [x] `downloadable` accepted on upload by the API; uploads from the interface use the user's default.
- [ ] Reader endpoints for EPUB: the spine and each resource served on its own, so the raw file never reaches the reader.
- [ ] Reader endpoints for PDF: each page served on its own (pdfcpu, no CGO).
- [ ] Readium LCP (ISO/IEC 23078) protected downloads, with the EDRLab certificate and Thorium setup left to the instance administrator.
- [x] Decide: author directory from `name` or `sort_name`.
- [x] Decide: second level from the Work or the Expression.
- [x] Decide: moving uncataloged files into the library once cataloged.
- [x] Decide: several authors, no author (anthologies) and omnibus editions.
- [x] Decide: shape of the storage interface (a path or a domain entity).

### Two-way sync with the folder

- [ ] Periodic scan.
- [ ] Reconciliation between the files in storage and the File rows.

### Integrity

- [ ] Last-modified time and a state (`present`, `missing`, `modified`) on `File`; missing Files are marked, never deleted.
- [ ] Cheap check (size and last-modified time) when opening a Document, full SHA-256 in the periodic scan.
- [ ] Warn before opening a file changed by hand.
- [ ] "Update signature" action.

### Metadata extraction

- [x] Tell `dc:creator` from `dc:contributor` in `documents.Contributor`.
- [ ] PDF metadata extraction.
- [x] Keep every role a contributor declares, with its scheme.
- [x] Drop contributors named after software (calibre, Sigil…).

### Users and sharing

- [x] Document `visibility` (`private` / `public` to the instance's users), set on upload and by the owner, defaulting to the user's setting.
- [ ] Documents visible without login (public to anyone), as a third visibility level.
- [ ] Per-user data (holding): reading status, rating, progress.
- [ ] Who may upload Documents (`everyone` by default, or `admin` only, leaving the other users read-only), as an instance setting.
- [ ] Configurable behavior for a deleted user's Documents.
- [ ] Orphan cleanup of Files no longer referenced.

### Annotations

- [ ] Highlights and comments on a selected passage, following the W3C Web Annotation Data Model, anchored with EPUB CFI and a text quote (EPUB) or a page and a text quote (PDF).
- [ ] Annotation visibility (`private` / `public`), chosen before publishing, seen only by users who see the Document.
- [ ] Default visibility of new annotations (`private`), as a user setting.
- [ ] Likes and dislikes on public annotations.
- [ ] Replies on public annotations.
- [ ] Endpoint listing a Document's annotations: the user's own and the public ones.
- [ ] Popular highlights: the most highlighted passages of a book.
- [ ] Instance setting to turn public annotations, reactions and popular highlights off.
- [ ] Instance setting to turn annotations and comments off altogether (on by default).
- [ ] Limits on annotations and comments (how many per user over a period, and their length), as instance settings with defaults.
- [ ] Moderation state on public annotations and replies (`published`, `pending`, `hidden`).
- [ ] Native modlet support: public annotations and replies sent to a modlet instance as reports, its verdicts applied to their moderation state.
- [ ] modlet address, credentials and profile, as instance settings (off by default).
- [ ] Decide: moderation before or after publishing, and what a `negative` or `inconclusive` verdict does.
- [ ] Decide: popular highlights per File or per Manifestation, since positions differ between files of one edition.
- [ ] Decide: whether private highlights count, anonymously, in popular highlights.
- [ ] Decide: replies nested or one level deep.

### Fixes

- [x] Size limit on multipart uploads.
- [x] 422 instead of 500 for upload file names over 255 bytes.
- [x] `original_filename` in `DocumentDto`.
- [x] `GetDocument` response with a `Body`.

## Auth

- [x] Token required on every endpoint but register and login.
- [x] Normalize the username with PRECIS before the login query.
- [x] `admin` role: the first registered user becomes admin.
- [x] `LUM_REGISTRATION` (`closed` by default: only the admin creates accounts).
- [x] `LUM_USER_VISIBILITY` (`public`, `private`, `user_choice` by default, with users private unless they choose).
- [x] User settings entity, with the default visibility of new Documents (`private`) and of the profile.
- [x] `GET /users/me` and `GET` / `PATCH /users/me/settings`.
- [x] Instance settings editable by the admin through the API (`/system/settings`), locked where the configuration file or the environment sets them.
- [ ] Invitation links.
- [ ] Admin endpoints to change roles and delete accounts.
- [ ] Revoke tokens on logout and password change.

## Catalog

### Cataloging

- [x] Map extracted metadata to Work, Expression, Manifestation and Agents.
- [x] Match existing Manifestations, Agents, Works and Expressions.
- [x] Drop placeholder values ("Unknown", "Desconhecido"…) when cleaning metadata.
- [ ] Similar Agent names as suggestions in the review queue, never merged automatically.
- [x] Fill missing data from external metadata APIs.
- [ ] Review queue for files that cannot be matched.
- [ ] Setting to turn the review queue off: merge what it can automatically, or always create new records without asking.
- [ ] Decide: review queue item kinds, ownership, accept and reject, API.
- [x] Move the metadata mapper out of `internal/domain` into `internal/application`.
- [x] Decide: sync or async cataloging, providers, precedence between file and API data, privacy setting.
- [x] River job queue on SQLite, with `uow.Transaction(ctx)` to enqueue in the unit of work.
- [x] Metadata source contract in the domain, and the Open Library adapter.
- [x] Setting that lists the active metadata sources.
- [ ] User-configurable precedence between file and source data.
- [ ] Per-user choice of metadata sources, within those the instance enables.
- [ ] Configurable lists of placeholder values and of software contributors to drop.
- [x] Decide: MARC relator codes outside the role enums, and the level of `ill`.
- [x] MARC relator list and code ↔ role mapping in `internal/domain/catalog`.
- [x] `relator_code` on the contribution entities.

### Reading

- [x] `GET` by id and listing of Manifestations, Works, Expressions and Agents, with summaries of linked records embedded.
- [x] `DocumentDto` with a summary of its Manifestation (title, authors, publication date) instead of `manifestation_id`.
- [x] Nested routes for composition (`/works/{id}/expressions`, `/agents/{id}/names`, `/agents/{id}/relations`), filters for N:N links (`?work_id=`, `?agent_id=&role=`).
- [x] Catalog records visible only through a Document the user can see.
- [x] Sort key column (folded `sort_title` / `sort_name`) as the default order.
- [x] `?q=` substring search on the match key columns.
- [ ] `?sort=` to choose another order.
- [ ] Locale-aware collation (UCA / CLDR).
- [ ] Full-text search (SQLite FTS5).
- [ ] Recompute the match and sort keys of rows written before those columns existed (migrations only approximate them with `lower()`).

### Modeling

- [ ] Series, with fractional numbering.
- [ ] Subjects (Thema).
- [ ] Hook that allows `publication_countries` only on `publisher` contributions.
- [ ] Seed the `Country` table from ISO 3166-1.
- [ ] Orphan cleanup of Agents no longer referenced.

## Clients

### Server

- [x] Instance name, as a setting the administrator changes (`LUM_INSTANCE_NAME`).
- [x] API under `/api/v1`, leaving the other paths to the interface.
- [x] `GET /api/v1/server`, without a token: name, version, registration and whether the instance needs its administrator.
- [x] Web interface built into the binary and served by lum.

### Web interface

- [x] SvelteKit (single-page application) and shadcn-svelte in `web/`.
- [x] Typed API client generated from the OpenAPI document.
- [x] Interface in English and Portuguese, following the browser's language.
- [ ] Language choice, as a user setting.
- [ ] Skeuomorphic theme, as the interface's default look.
- [ ] Theme choice, as a user setting.
- [ ] Default theme, as an instance setting.
- [ ] Instance setting that lets users choose their theme (allowed by default) or holds everyone to the default.
- [x] Interface build and checks in the Nix build and CI.
- [x] Sign-in, first setup and registration screens.
- [x] Documents screen: list and upload.
- [x] Drag and drop over the whole documents screen, with a drop overlay shown only while dragging.
- [x] Upload button at the top of the screen.
- [x] Upload icon and message only while the user has no documents.
- [ ] Upload controls hidden from users who may not upload.
- [x] Document screen: detail, edit and download.
- [ ] Downloads the browser saves as they arrive, through a link that needs no bearer token.
- [x] User settings screen.
- [x] System settings screen, for the administrator.

### MCP

- [ ] MCP server with every capability of the API, acting with the permissions of the user it authenticates as.
- [ ] Tokens with narrower permissions than their user's (read-only, no administration), for the MCP and other integrations.
- [ ] Instance setting to turn the MCP server off (on by default).
- [ ] Decide: MCP transport (streamable HTTP in the lum binary, stdio) and authentication (OAuth 2.1 as the MCP specification asks, or personal tokens).

### Desktop and mobile apps

- [ ] Desktop apps (Windows, macOS, Linux) with Tauri 2, sharing the web interface.
- [ ] lum as the desktop app's sidecar: a local library with no server to set up.
- [ ] Local mode for the sidecar: listening only on the computer, with no sign-up.
- [ ] Android and iOS apps with Tauri 2, as clients.
- [ ] Choosing among several saved servers in the apps.
- [ ] CORS for the apps' origins, and further allowed origins as a setting.
- [ ] Choosing another server from the browser too.
- [ ] Offline reading on mobile, once Readium LCP exists.
- [ ] Builds and signing of the apps in CI.
