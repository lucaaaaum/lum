package database

import (
	"context"
	"database/sql"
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
