package database

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"lum/ent"
	_ "lum/ent/runtime"
)

func TestMigrateCreatesAUsableSchemaAndIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lum.db")

	for range 2 {
		if err := Migrate(path); err != nil {
			t.Fatalf("Migrate() error = %v", err)
		}
	}

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	ctx := context.Background()
	author, err := client.User.Create().SetUsername("machado").Save(ctx)
	if err != nil {
		t.Fatalf("creating a user on the migrated schema: %v", err)
	}
	if _, err := client.UserPassword.Create().SetUser(author).SetHash("hash").Save(ctx); err != nil {
		t.Fatalf("creating a password on the migrated schema: %v", err)
	}

	var foreignKeys int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		t.Fatal(err)
	}
	if foreignKeys != 1 {
		t.Errorf("foreign_keys = %d, want 1", foreignKeys)
	}
}

func TestCheckForeignKeysReportsOrphans(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "orphans.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{
		"CREATE TABLE works (id integer PRIMARY KEY)",
		"CREATE TABLE expressions (id integer PRIMARY KEY, work_id integer REFERENCES works (id))",
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	if err := checkForeignKeys(db); err != nil {
		t.Fatalf("checkForeignKeys() on consistent rows = %v", err)
	}

	if _, err := db.Exec("INSERT INTO expressions (id, work_id) VALUES (1, 42)"); err != nil {
		t.Fatal(err)
	}
	err = checkForeignKeys(db)
	if err == nil || !strings.Contains(err.Error(), "expressions") {
		t.Errorf("checkForeignKeys() on an orphan = %v, want an error naming expressions", err)
	}
}

func TestMigrateJobsCreatesRiverTablesAndIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lum.db")

	for range 2 {
		if err := MigrateJobs(t.Context(), path); err != nil {
			t.Fatalf("MigrateJobs() error = %v", err)
		}
	}

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var jobs int
	if err := db.QueryRow("SELECT count(*) FROM river_job").Scan(&jobs); err != nil {
		t.Fatalf("querying River's job table: %v", err)
	}
}

func TestAccountsMigrationMakesTheOldestUserTheAdministrator(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lum.db")
	migrateTo(t, path, 20261216113740)
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{
		"INSERT INTO users (id, created_at, updated_at, username) VALUES ('0193a000-0000-7000-8000-000000000002', '2026-01-02', '2026-01-02', 'capitu')",
		"INSERT INTO users (id, created_at, updated_at, username) VALUES ('0193a000-0000-7000-8000-000000000001', '2026-01-01', '2026-01-01', 'machado')",
		"INSERT INTO user_passwords (id, created_at, updated_at, hash, user_id) VALUES ('0193a000-0000-7000-8000-000000000003', '2026-01-01', '2026-01-01', 'hash', '0193a000-0000-7000-8000-000000000001')",
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}

	if err := Migrate(path); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	rows, err := db.Query("SELECT username, role FROM users ORDER BY username")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var roles []string
	for rows.Next() {
		var username, role string
		if err := rows.Scan(&username, &role); err != nil {
			t.Fatal(err)
		}
		roles = append(roles, username+"="+role)
	}
	if got := strings.Join(roles, ","); got != "capitu=member,machado=admin" {
		t.Errorf("roles = %s, want the oldest account, machado, as the administrator", got)
	}
}

func TestSeveralCollectionsMigrationKeepsEachHighlightInItsCollection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lum.db")
	migrateTo(t, path, 20261223135528)
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{
		"INSERT INTO users (id, created_at, updated_at, username) VALUES ('0193a000-0000-7000-8000-000000000001', '2026-01-01', '2026-01-01', 'machado')",
		"INSERT INTO removed_documents (id, created_at, updated_at, title, sha256) VALUES ('0193a000-0000-7000-8000-000000000002', '2026-01-01', '2026-01-01', 'Dom Casmurro', 'abc')",
		"INSERT INTO annotation_collections (id, created_at, updated_at, name, color, user_id) VALUES ('0193a000-0000-7000-8000-000000000003', '2026-01-01', '2026-01-01', 'Frases', '#4a90c2', '0193a000-0000-7000-8000-000000000001')",
		"INSERT INTO annotations (id, created_at, updated_at, motivation, unit_id, exact, progression, total_progression, removed_document_id, user_id, collection_id) VALUES ('0193a000-0000-7000-8000-000000000004', '2026-01-02', '2026-01-03', 'highlighting', 'chapter-1', 'olhos de ressaca', 0.1, 0.1, '0193a000-0000-7000-8000-000000000002', '0193a000-0000-7000-8000-000000000001', '0193a000-0000-7000-8000-000000000003')",
		"INSERT INTO annotations (id, created_at, updated_at, motivation, unit_id, exact, progression, total_progression, removed_document_id, user_id) VALUES ('0193a000-0000-7000-8000-000000000005', '2026-01-02', '2026-01-02', 'highlighting', 'chapter-1', 'cigana oblíqua', 0.2, 0.2, '0193a000-0000-7000-8000-000000000002', '0193a000-0000-7000-8000-000000000001')",
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}

	if err := Migrate(path); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	rows, err := db.Query("SELECT annotations.exact, collection_entries.created_at FROM collection_entries JOIN annotations ON annotations.id = collection_entries.annotation_id WHERE collection_entries.collection_id = '0193a000-0000-7000-8000-000000000003'")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var entries []string
	for rows.Next() {
		var exact, created string
		if err := rows.Scan(&exact, &created); err != nil {
			t.Fatal(err)
		}
		entries = append(entries, exact+" "+created[:10])
	}
	if got := strings.Join(entries, ","); got != "olhos de ressaca 2026-01-02" {
		t.Errorf("entries = %s, want the highlight that was in Frases, put in when it was made", got)
	}
}

func TestOwnerNoteMigrationKeepsWhatWasWritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lum.db")
	migrateTo(t, path, 20261223221307)
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{
		"INSERT INTO files (id, created_at, updated_at, media_type, size, sha256, path) VALUES ('0193a000-0000-7000-8000-000000000001', '2026-01-01', '2026-01-01', 'application/pdf', 1, 'abc', 'abc.pdf')",
		"INSERT INTO documents (id, created_at, updated_at, description, file_id) VALUES ('0193a000-0000-7000-8000-000000000002', '2026-01-01', '2026-01-01', 'Page 35 is missing', '0193a000-0000-7000-8000-000000000001')",
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}

	if err := Migrate(path); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	var note string
	if err := db.QueryRow("SELECT owner_note FROM documents").Scan(&note); err != nil {
		t.Fatal(err)
	}
	if note != "Page 35 is missing" {
		t.Errorf("owner_note = %q, want what the description held", note)
	}
}

func migrateTo(t *testing.T, path string, version uint) {
	t.Helper()
	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	migrator, err := migrate.NewWithSourceInstance("iofs", source, "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer migrator.Close()
	if err := migrator.Migrate(version); err != nil {
		t.Fatal(err)
	}
}

func TestTheDatabaseGoesWhereItsPathSays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "50% #1?.db")
	if err := Migrate(path); err != nil {
		t.Fatal(err)
	}
	if err := MigrateJobs(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("SELECT 1 FROM users"); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Error(err)
	}
}
