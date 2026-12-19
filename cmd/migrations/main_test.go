package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTheMigrationsMatchTheEntSchema(t *testing.T) {
	dir := copyOfMigrations(t)
	before := migrationFiles(t, dir)

	if err := run(context.Background(), []string{"check"}, dir); err != nil {
		t.Fatalf("run: %v", err)
	}
	if after := migrationFiles(t, dir); !slices.Equal(after, before) {
		t.Errorf("migrations = %v, want them unchanged, since the schema has no change to migrate", after)
	}
}

func copyOfMigrations(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", migrationsDir))); err != nil {
		t.Fatal(err)
	}
	return dir
}

func migrationFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestGenerateWritesTheMissingMigration(t *testing.T) {
	dir := copyOfMigrations(t)
	files := migrationFiles(t, dir)
	last := files[len(files)-2]
	if err := os.Remove(filepath.Join(dir, last)); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"-hash"}, dir); err != nil {
		t.Fatalf("run -hash: %v", err)
	}

	if err := run(context.Background(), []string{"again"}, dir); err != nil {
		t.Fatalf("run: %v", err)
	}
	written := slices.DeleteFunc(migrationFiles(t, dir), func(name string) bool { return slices.Contains(files, name) })
	if len(written) != 1 || !strings.HasSuffix(written[0], "_again.up.sql") {
		t.Fatalf("written = %v, want one _again.up.sql migration", written)
	}
	if readFile(t, filepath.Join(dir, written[0])) == "" {
		t.Error("the written migration is empty")
	}
	if err := run(context.Background(), []string{"check"}, dir); err != nil {
		t.Fatalf("run check: %v", err)
	}
	if after := migrationFiles(t, dir); len(after) != len(files) {
		t.Errorf("migrations = %v, want nothing more once the schema is matched", after)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestHashRewritesTheSum(t *testing.T) {
	dir := copyOfMigrations(t)
	sum := filepath.Join(dir, "atlas.sum")
	want := readFile(t, sum)
	if err := os.WriteFile(sum, []byte("h1:stale\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := run(context.Background(), []string{"-hash"}, dir); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := readFile(t, sum); got != want {
		t.Errorf("atlas.sum =\n%s\nwant\n%s", got, want)
	}
}

func TestRunRejectsBadInvocations(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	tests := []struct {
		name string
		args []string
		dir  string
		want string
	}{
		{"no name", nil, missing, "usage:"},
		{"two names", []string{"a", "b"}, missing, "usage:"},
		{"hash of a missing directory", []string{"-hash"}, missing, "failed to hash the migrations"},
		{"generate into a missing directory", []string{"add_series"}, missing, "failed to generate the migration"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := run(context.Background(), tt.args, tt.dir)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("run = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}
