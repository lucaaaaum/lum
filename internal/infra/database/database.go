// Package database opens lum's SQLite database and keeps its schema up to date.
package database

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.up.sql
var migrations embed.FS

// Open opens the database file at path. Foreign keys are always on, because the
// OnDelete rules depend on them. Write transactions take the write lock as they
// begin (_txlock=immediate), so two of them wait on busy_timeout instead of
// failing when a read turns into a write.
func Open(path string) (*sql.DB, error) {
	return sql.Open("sqlite", uri(path, "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"))
}

// A path may hold the characters that end one in a URI, as a user's home
// directory does not ask lum which characters to use.
var pathEscaper = strings.NewReplacer("%", "%25", "?", "%3F", "#", "%23")

func uri(path, query string) string {
	return "file:" + pathEscaper.Replace(path) + "?" + query
}

// Migrate applies the embedded migrations the database at path has not run yet.
//
// It uses a connection of its own with foreign keys off: each migration runs in
// a transaction, where SQLite ignores PRAGMA foreign_keys, and Atlas alters a
// table by rebuilding it, so dropping the old table would otherwise cascade into
// its children. The keys are checked once every migration is in.
func Migrate(path string) (err error) {
	db, err := sql.Open("sqlite", uri(path, "_pragma=busy_timeout(5000)"))
	if err != nil {
		return err
	}
	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		return errors.Join(err, db.Close())
	}
	// The driver's Close closes db too, which is why db is not the
	// application's own connection.
	driver, err := sqlite.WithInstance(db, &sqlite.Config{})
	if err != nil {
		return errors.Join(err, db.Close())
	}
	migrator, err := migrate.NewWithInstance("iofs", source, "sqlite", driver)
	if err != nil {
		return errors.Join(err, driver.Close())
	}
	defer func() {
		sourceErr, driverErr := migrator.Close()
		err = errors.Join(err, sourceErr, driverErr)
	}()

	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return checkForeignKeys(db)
}

func checkForeignKeys(db *sql.DB) error {
	rows, err := db.Query("PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	defer rows.Close()
	if rows.Next() {
		var table, parent string
		var rowId sql.NullInt64
		var foreignKey int
		if err := rows.Scan(&table, &rowId, &parent, &foreignKey); err != nil {
			return err
		}
		return fmt.Errorf("the migrations left rows in %s referencing missing rows in %s", table, parent)
	}
	return rows.Err()
}
