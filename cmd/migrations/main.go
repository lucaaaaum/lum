package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"text/template"
	"time"

	atlasmigrate "ariga.io/atlas/sql/migrate"
	"ariga.io/atlas/sql/sqltool"
	"charm.land/log/v2"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/schema"
	_ "modernc.org/sqlite"

	"lum/ent/migrate"
)

const migrationsDir = "internal/infra/database/migrations"

func main() {
	if err := run(context.Background(), os.Args[1:], migrationsDir); err != nil {
		log.Fatal(err)
	}
}

// run writes the migration named by args[0] into dir, or rewrites dir's
// atlas.sum when args[0] is -hash.
func run(ctx context.Context, args []string, dir string) error {
	if len(args) != 1 {
		return errors.New("usage: go run ./cmd/migrations <name> | -hash")
	}
	if args[0] == "-hash" {
		if err := hash(dir); err != nil {
			return fmt.Errorf("failed to hash the migrations: %w", err)
		}
		return nil
	}
	if err := generate(ctx, dir, args[0]); err != nil {
		return fmt.Errorf("failed to generate the migration: %w", err)
	}
	return nil
}

// hash rewrites atlas.sum after a generated migration is edited by hand, for
// changes Atlas can't plan on its own, such as renaming a column without
// dropping its data.
func hash(path string) error {
	dir, err := sqltool.NewGolangMigrateDir(path)
	if err != nil {
		return err
	}
	sum, err := dir.Checksum()
	if err != nil {
		return err
	}
	return atlasmigrate.WriteSumFile(dir, sum)
}

func generate(ctx context.Context, path, name string) error {
	db, err := openDevDatabase()
	if err != nil {
		return err
	}
	defer db.Close()

	dir, err := sqltool.NewGolangMigrateDir(path)
	if err != nil {
		return err
	}
	formatter, err := newFormatter()
	if err != nil {
		return err
	}
	err = migrate.NewSchema(entsql.OpenDB(dialect.SQLite, db)).NamedDiff(ctx, name,
		schema.WithDir(dir),
		schema.WithFormatter(formatter),
		schema.WithMigrationMode(schema.ModeReplay),
		schema.WithDialect(dialect.SQLite),
		schema.WithDropColumn(true),
		schema.WithDropIndex(true),
		schema.WithErrNoPlan(true),
	)
	if errors.Is(err, atlasmigrate.ErrNoPlan) {
		log.Info("the migrations already match the ent schema")
		return nil
	}
	return err
}

// openDevDatabase gives Atlas the empty database it replays the migrations on:
// an in-memory one, shared by the pool's connections and gone once closed.
func openDevDatabase() (*sql.DB, error) {
	suffix := make([]byte, 8)
	rand.Read(suffix)
	return sql.Open("sqlite", "file:lum_migrations_"+hex.EncodeToString(suffix)+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
}

// newFormatter writes golang-migrate files with no down migration, since the
// schema only rolls forward.
func newFormatter() (atlasmigrate.Formatter, error) {
	name, err := template.New("name").Funcs(template.FuncMap{"now": now}).
		Parse("{{ now }}{{ with .Name }}_{{ . }}{{ end }}.up.sql")
	if err != nil {
		return nil, err
	}
	content, err := template.New("content").
		Parse(`{{ range .Changes }}{{ with .Comment }}-- {{ println . }}{{ end }}{{ printf "%s;\n" .Cmd }}{{ end }}`)
	if err != nil {
		return nil, err
	}
	return atlasmigrate.NewTemplateFormatter(name, content)
}

func now() string {
	return time.Now().UTC().Format("20060102150405")
}
