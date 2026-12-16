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

- [ ] TOML configuration file, with precedence default < file < environment.

### Releases

- [x] CI on every PR: `nix build` and `go test ./...`.
- [x] Release rules check on PRs into `main` and `support/vN`.
- [x] Release workflow: version tag and binaries on merge.

## Documents

### Storage

- [ ] Human-readable library layout (author / work / manifestation), built from the catalog.
- [ ] Move the file and update `File.path` when catalog metadata changes, behind a setting.
- [ ] Endpoint to download a Document's file.
- [ ] Download name (`Content-Disposition`) from the Document's own catalog data.
- [ ] Decide: author directory from `name` or `sort_name`.
- [ ] Decide: second level from the Work or the Expression.
- [ ] Decide: moving uncataloged files into the library once cataloged.
- [ ] Decide: several authors, no author (anthologies) and omnibus editions.
- [ ] Decide: shape of the storage interface (a path or a domain entity).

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
- [ ] Keep every role a contributor declares, with its scheme.
- [ ] Drop contributors named after software (calibre, Sigil…).

### Users and sharing

- [ ] Document `visibility`, so users can share their books.
- [ ] Per-user data (holding): reading status, rating, progress, annotations.
- [ ] Configurable behavior for a deleted user's Documents.
- [ ] Orphan cleanup of Files no longer referenced.

### Fixes

- [x] Size limit on multipart uploads.
- [x] 422 instead of 500 for upload file names over 255 bytes.
- [x] `original_filename` in `DocumentDto`.
- [x] `GetDocument` response with a `Body`.

## Auth

- [ ] User settings entity.

## Catalog

### Cataloging

- [ ] Map extracted metadata to Work, Expression, Manifestation and Agents.
- [ ] Match existing Manifestations, Agents, Works and Expressions.
- [ ] Drop placeholder values ("Unknown", "Desconhecido"…) when cleaning metadata.
- [ ] Similar Agent names as suggestions in the review queue, never merged automatically.
- [ ] Fill missing data from external metadata APIs.
- [ ] Review queue for files that cannot be matched.
- [ ] Setting to turn the review queue off: merge what it can automatically, or always create new records without asking.
- [ ] Decide: review queue item kinds, ownership, accept and reject, API.
- [x] Move the metadata mapper out of `internal/domain` into `internal/application`.
- [x] Decide: sync or async cataloging, providers, precedence between file and API data, privacy setting.
- [ ] River job queue on SQLite, with `uow.Transaction(ctx)` to enqueue in the unit of work.
- [ ] Metadata source contract in the domain, and the Open Library adapter.
- [ ] Setting that lists the active metadata sources.
- [ ] User-configurable precedence between file and source data.
- [ ] Per-user choice of metadata sources, within those the instance enables.
- [ ] Configurable lists of placeholder values and of software contributors to drop.
- [x] Decide: MARC relator codes outside the role enums, and the level of `ill`.
- [x] MARC relator list and code ↔ role mapping in `internal/domain/catalog`.
- [x] `relator_code` on the contribution entities.

### Modeling

- [ ] Series, with fractional numbering.
- [ ] Subjects (Thema).
- [ ] Hook that allows `publication_countries` only on `publisher` contributions.
- [ ] Seed the `Country` table from ISO 3166-1.
- [ ] Orphan cleanup of Agents no longer referenced.
