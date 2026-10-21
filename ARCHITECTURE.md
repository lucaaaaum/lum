# Architecture

## Storage

### Current state

- `File.path` is relative to the storage root and slash-separated, so it works on local disk and object storage alike. The backend (local, S3…) is instance configuration, behind `documents.StorageService` in `internal/domain`, implemented in `internal/infra`.
- The local backend (`internal/infra/documents/filesystem`) is rooted at `LUM_DATA_DIR`.
- Uploads are stored as `uncataloged/<UUIDv7>.<ext>`, a sibling of the future catalog tree, so no author directory can collide with it.
- `Document.original_filename` keeps the name a file was uploaded with. It lives on the Document, not on the File, because a shared File would otherwise carry another user's file name.

### Shared files

`File` → `Document` is 1:N. Two users adding the same bytes by accident get two Documents on one File, found through the unique `sha256`. The API never exposes `path` and never reveals that the file already existed, so another user's private Document stays private. Once the library layout exists, the path follows the oldest Document.

### Library layout (planned)

Files stored as a human-readable library, the way Calibre, Lidarr and Jellyfin lay out theirs: an author directory, a subdirectory per work and one file per manifestation.

```
Machado de Assis/
  Dom Casmurro (1899)/
    Dom Casmurro (1899, Garnier).epub
    Dom Casmurro (en, 1997, Oxford University Press).pdf
```

- The path is derived from the catalog, so the application moves the file and updates `path` when the metadata changes. Renaming on metadata change is a setting (like Lidarr's "Rename Books"), so lum does not undo a layout the user arranged by hand.
- The path is built by a pure function in the application layer; it can later become a configurable naming template.
- The download name comes from the same naming function applied to that Document's own catalog data, falling back to `Document.original_filename` when it has no Manifestation. Taking it from `path` would give a Document the name chosen for another Document that shares its File.
- File names must be valid everywhere: strip `/ \ : * ? " < > |`, cap each component at 255 bytes, normalize to NFC, and suffix collisions (`(2)`), keeping case-insensitive filesystems in mind.

### Two-way sync with the folder (planned)

Changes made by hand in the library folder are picked up by lum.

- The watcher waits until a file stops growing and ignores lum's own temporary files.
- The periodic scan is always needed: NFS, SMB and S3 send no events, and the watcher misses changes while lum is down.
- Reconciliation, per file on disk:
  - known path, same size and mtime: skip without reading it;
  - unknown path whose digest matches a File whose path is gone: a move, update `path`;
  - unknown path and unknown digest: a new file, create File and Document, read embedded metadata and queue what cannot be matched for review;
  - known path with different contents: mark the File `modified`.
- A File missing from disk is marked `missing`, never deleted: the drive may just be unmounted.
- Manual moves change only `path`, never catalog metadata. Parsing names out of folder names is lossy.
- Files dropped into the folder have no owner (`owner` is already optional).

### Integrity (planned)

`File.sha256` and `File.size` are immutable: they are the trusted signature of the bytes.

- Opening a Document runs a cheap `stat` (size and mtime); the full SHA-256 runs in the background scan. A mismatch marks the File `modified`, and opening it warns the user that it was changed by hand and asks for confirmation.
- "Update signature" is an explicit action: in one transaction it creates a new File with the new digest, repoints every Document to it and deletes the old row. A new File id also flags that positions tied to the old bytes (EPUB CFI progress, annotations) may be stale.
- Only the owner of the Document that defines the path, or an admin, may update the signature, since a shared File affects every Document that uses it.

This guards against accidental or manual edits, not against an attacker who can write to both the disk and the database.

## Cataloging

### Current state

- The client sends only the file (and an optional description), never a Manifestation; the catalog is derived from the file.
- `documents.MetadataExtractor` reads embedded metadata into `documents.Metadata`. The EPUB implementation lives in `internal/infra/documents/metadata`.
- ISBN and ISSN normalization lives in `internal/domain/identifiers`, shared by the `ManifestationIdentifier` hook and by queries.
- `MetadataToEntityMapper.MapMetadataToEntity` (`internal/domain/documents/services.go`) is a draft.

### Rules

- One Document, one Manifestation.
- Always use the first ISBN in the file's identifiers; other ISBNs (often the print edition's) are ignored.
- If a Manifestation with that ISBN exists, link the Document to it and stop.
- Otherwise derive everything from the file: Work, Expression and Manifestation. Translations will create duplicate Works for now.
- `dc:creator` without a role → `author` on the Work; `dc:contributor` without a role → `contributor` (ctb) on the Manifestation.
- Agents are matched by case-insensitive name for now.

## Users and sharing (planned)

- Sharing means several users reaching the same Document.
- Per-user data (reading status, rating, progress via EPUB CFI, annotations via W3C Web Annotation) lives in its own entity, a holding, not on `Document` or `File`.
- Deleting a user's Documents becomes application-level logic, configurable per instance or per Document. Today the FK uses SetNull as a placeholder.
- User settings (locale and other preferences) live in a separate entity, not on `User`.

## Catalog modeling (planned)

- Series carry a sort key and fractional numbering ("2.5"); serials use ISSN.
- Subjects use Thema, probably N:N to Work. Agents can be subjects of works (biographies), which orphan cleanup must consider.
