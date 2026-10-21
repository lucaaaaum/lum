# Roadmap

## Storage

- [ ] Human-readable library layout (author / work / manifestation), built from the catalog.
- [ ] Move the file and update `File.path` when catalog metadata changes, behind a setting.
- [ ] Download name (`Content-Disposition`) from the Document's own catalog data.
- [ ] Decide: author directory from `name` or `sort_name`.
- [ ] Decide: second level from the Work or the Expression.
- [ ] Decide: moving uncataloged files into the library once cataloged.
- [ ] Decide: several authors, no author (anthologies) and omnibus editions.
- [ ] Decide: shape of the storage interface (a path or a domain entity).

## Two-way sync with the folder

- [ ] Watcher (`fsnotify`) for local disk.
- [ ] Periodic scan.
- [ ] Reconciliation between the files on disk and the File rows.
- [ ] Mark Files missing from disk instead of deleting them.

## Integrity

- [ ] `mtime` and a state (`present`, `missing`, `modified`) on `File`.
- [ ] Cheap `stat` when opening a Document, full SHA-256 in the background scan.
- [ ] Warn before opening a file changed by hand.
- [ ] "Update signature" action.

## Cataloging

- [ ] Map extracted metadata to Work, Expression, Manifestation and Agents.
- [ ] Tell `dc:creator` from `dc:contributor` in `documents.Contributor`.
- [ ] Similarity (fuzzy) matching of Agent names.
- [ ] Fill missing data from external metadata APIs.
- [ ] PDF metadata extraction.
- [ ] Review queue for files that cannot be matched.
- [ ] Decide: where the mapper lives and whether it runs in the upload's transaction.
- [ ] Decide: sync or async cataloging, providers, precedence between file and API data, privacy setting.
- [ ] Decide: MARC relator codes outside the role enums, and the level of `ill`.

## Fixes

- [ ] Size limit on multipart uploads.
- [ ] 422 instead of 500 for upload file names over 255 bytes.
- [ ] `original_filename` in `DocumentDTO`.
- [ ] `GetDocument` response with a `Body`.

## Users and sharing

- [ ] Document `visibility`, so users can share their books.
- [ ] Per-user data (holding): reading status, rating, progress, annotations.
- [ ] Configurable behavior for a deleted user's Documents.
- [ ] User settings entity.
- [ ] Orphan cleanup (Agents and Files no longer referenced).

## Catalog modeling

- [ ] Series, with fractional numbering.
- [ ] Subjects (Thema).
- [ ] Hook that allows `publication_countries` only on `publisher` contributions.
- [ ] Seed the `Country` table from ISO 3166-1.
