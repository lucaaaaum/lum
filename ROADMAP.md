# Roadmap

Planned work and design decisions already taken but not yet implemented. Conventions for code that exists today live in [AGENTS.md](AGENTS.md); when an item here ships, move its rules there and remove it from this file.

## Storage and library folder

### Library layout

Files are stored as a human-readable library, the way Calibre, Lidarr and Jellyfin lay out theirs: an author directory, a subdirectory per work and one file per manifestation.

```
Machado de Assis/
  Dom Casmurro (1899)/
    Dom Casmurro (1899, Garnier).epub
    Dom Casmurro (en, 1997, Oxford University Press).pdf
```

- `File.path` is relative to the storage root and slash-separated, so it works on local disk and object storage alike. The backend (local, S3…) is instance configuration (`LUM_STORAGE_*`), behind a storage interface in `internal/domain`, implemented in `internal/infra`.
- The path is derived from the catalog, so the application moves the file and updates `path` when the metadata changes. Renaming on metadata change is a setting (like Lidarr's "Rename Books"), so lum does not undo a layout the user arranged by hand.
- The path is built by a pure function in the application layer; it can later become a configurable naming template.
- A Document has no stored file name. The name shown and sent on download (`Content-Disposition`) comes from the same naming function applied to that Document's own catalog data, falling back to the base name of `path` when it has no Manifestation. Taking it from `path` alone would give a Document the name chosen for another Document that shares its File. The name of an uncataloged upload only seeds its first `path`.
- File names must be valid everywhere: strip `/ \ : * ? " < > |`, cap each component at 255 bytes, normalize to NFC, and suffix collisions (`(2)`), keeping case-insensitive filesystems in mind.

Open decisions:

- [ ] Author directory from `name` or `sort_name`.
- [ ] Second level: Work or Expression.
- [ ] Directory for Documents without a Manifestation, and moving them once cataloged.
- [ ] Rules for several authors, no author (anthologies) and omnibus editions.

### Two-way sync with the folder

Changes made by hand in the library folder are picked up by lum.

- [ ] Watcher (`fsnotify`) for immediate updates on local disk, waiting until a file stops growing and ignoring lum's own temporary files.
- [ ] Periodic scan, always needed: NFS, SMB and S3 send no events, and the watcher misses changes while lum is down.
- [ ] Reconciliation, per file on disk:
  - known path, same size and mtime: skip without reading it;
  - unknown path whose digest matches a File whose path is gone: a move, update `path`;
  - unknown path and unknown digest: a new file, create File and Document, read embedded metadata (EPUB OPF, PDF XMP) and queue what cannot be matched for review;
  - known path with different contents: mark the File `modified` (see below).
- [ ] A File missing from disk is marked `missing`, never deleted: the drive may just be unmounted.
- [ ] Manual moves change only `path`, never catalog metadata. Parsing names out of folder names is lossy.
- [ ] Files dropped into the folder have no owner (`owner` is already optional).

### Integrity

`File.sha256` and `File.size` are immutable: they are the trusted signature of the bytes.

- [ ] Add `mtime` and a state (`present`, `missing`, `modified`) to `File`.
- [ ] Opening a Document runs a cheap `stat` (size and mtime); the full SHA-256 runs in the background scan. A mismatch marks the File `modified`.
- [ ] Opening a `modified` file warns the user that it was changed by hand and asks for confirmation.
- [ ] "Update signature" is an explicit action: in one transaction it creates a new File with the new digest, repoints every Document to it and deletes the old row. A new File id also flags that positions tied to the old bytes (EPUB CFI progress, annotations) may be stale.
- [ ] Only the owner of the Document that defines the path, or an admin, may update the signature, since a shared File affects every Document that uses it.

This guards against accidental or manual edits, not against an attacker who can write to both the disk and the database.

### Shared files

`File` → `Document` is 1:N. Two users adding the same bytes by accident get two Documents on one File, found through the unique `sha256`. The path follows the oldest Document. The API never exposes `path` and never reveals that the file already existed, so another user's private Document stays private.

## Users and sharing

- [ ] `visibility` on `Document`, so users can share their books with the others, like a library. Sharing means several users reaching the same Document.
- [ ] Per-user data (reading status, rating, progress via EPUB CFI, annotations via W3C Web Annotation) in its own entity, a holding, not on `Document` or `File`.
- [ ] What deleting a user does to their Documents: configurable per instance or per Document, as application-level logic. Today the FK uses SetNull as a placeholder.
- [ ] User settings (locale and other preferences) in a separate entity, not on `User`.
- [ ] Orphan cleanup (Agents and Files no longer referenced), once ownership is settled.

## Catalog modeling

- [ ] Series, with fractional numbering ("2.5") and a sort key; ISSN for serials.
- [ ] Subjects with Thema, probably N:N to Work. Agents can be subjects of works (biographies), which orphan cleanup must consider.
- [ ] A hook that allows `publication_countries` only on contributions with the `publisher` role.
- [ ] Seeding the `Country` table from ISO 3166-1.
