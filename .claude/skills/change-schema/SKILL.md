---
name: change-schema
description: "Regenerate Ent, re-vendor and write the versioned migration after changing anything under ent/schema/, or after any change to go.mod. Use whenever a schema is added, renamed, changed or removed, and when gopls or go build report missing entgo.io packages."
---

# Changing the schema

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

## Vendoring

`vendor/` is committed, and the Nix build depends on it (`vendorHash = null`). Whenever `go.mod` changes, including when `go generate` pulls in new Ent dependencies, run `go mod tidy && go mod vendor`. While `vendor/` is out of sync, `go build` and gopls report missing `entgo.io/ent/dialect/...` packages even though the code is fine. In that case, `GOFLAGS=-mod=mod` works as a temporary bypass.
