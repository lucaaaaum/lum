package filesystem

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func newService(t *testing.T) (*FilesystemStorageService, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := NewFilesystemStorageService(dir)
	if err != nil {
		t.Fatalf("NewFilesystemStorageService: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s, dir
}

func TestStoreWritesUnderRoot(t *testing.T) {
	s, dir := newService(t)

	if err := s.Store(t.Context(), "documents/Machado de Assis/Dom Casmurro.epub", strings.NewReader("capitu")); err != nil {
		t.Fatalf("Store: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "documents", "Machado de Assis", "Dom Casmurro.epub"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != "capitu" {
		t.Errorf("got %q, want %q", got, "capitu")
	}
	assertOnlyFiles(t, dir, "documents/Machado de Assis/Dom Casmurro.epub")
}

func TestStoreNeverOverwrites(t *testing.T) {
	s, dir := newService(t)
	if err := s.Store(t.Context(), "a.pdf", strings.NewReader("first")); err != nil {
		t.Fatalf("Store: %v", err)
	}

	err := s.Store(t.Context(), "a.pdf", strings.NewReader("second"))
	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("got %v, want fs.ErrExist", err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "a.pdf"))
	if string(got) != "first" {
		t.Errorf("got %q, want the first contents kept", got)
	}
}

func TestStoreCleansUpAfterFailedWrite(t *testing.T) {
	s, dir := newService(t)

	err := s.Store(t.Context(), "uncataloged/a.pdf", iotest.ErrReader(errors.New("connection reset")))
	if err == nil {
		t.Fatal("Store succeeded, want the read error")
	}
	assertOnlyFiles(t, dir)
}

func TestStoreRejectsPathsOutsideRoot(t *testing.T) {
	s, _ := newService(t)

	if err := s.Store(t.Context(), "../escaped.pdf", strings.NewReader("x")); err == nil {
		t.Fatal("Store succeeded, want an error for a path outside the root")
	}
}

func TestOpenReadsWhatWasStored(t *testing.T) {
	s, _ := newService(t)
	if err := s.Store(t.Context(), "uncataloged/a.epub", strings.NewReader("capitu")); err != nil {
		t.Fatalf("Store: %v", err)
	}

	content, err := s.Open(t.Context(), "uncataloged/a.epub")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer content.Close()
	if _, err := content.Seek(2, io.SeekStart); err != nil {
		t.Fatalf("Seek: %v", err)
	}
	if got, _ := io.ReadAll(content); string(got) != "pitu" {
		t.Errorf("read %q after seeking, want %q", got, "pitu")
	}

	if _, err := s.Open(t.Context(), "uncataloged/missing.epub"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open of a missing path: %v, want fs.ErrNotExist", err)
	}
	if _, err := s.Open(t.Context(), "../escaped.epub"); err == nil {
		t.Error("Open succeeded, want an error for a path outside the root")
	}
}

func TestDelete(t *testing.T) {
	s, dir := newService(t)
	if err := s.Store(t.Context(), "a.pdf", strings.NewReader("x")); err != nil {
		t.Fatalf("Store: %v", err)
	}

	if err := s.Delete(t.Context(), "a.pdf"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertOnlyFiles(t, dir)
}

func TestDeleteRemovesTheDirectoriesItEmpties(t *testing.T) {
	s, dir := newService(t)
	for _, p := range []string{"Machado de Assis/Dom Casmurro/a.epub", "Machado de Assis/Helena/b.epub"} {
		if err := s.Store(t.Context(), p, strings.NewReader("x")); err != nil {
			t.Fatalf("Store: %v", err)
		}
	}

	if err := s.Delete(t.Context(), "Machado de Assis/Dom Casmurro/a.epub"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertNoDir(t, filepath.Join(dir, "Machado de Assis", "Dom Casmurro"))
	assertOnlyFiles(t, dir, "Machado de Assis/Helena/b.epub")

	if err := s.Delete(t.Context(), "Machado de Assis/Helena/b.epub"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertNoDir(t, filepath.Join(dir, "Machado de Assis"))
	if _, err := os.Stat(dir); err != nil {
		t.Errorf("the root itself was removed: %v", err)
	}
}

func assertNoDir(t *testing.T, dir string) {
	t.Helper()
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%s still exists (%v)", dir, err)
	}
}

func assertOnlyFiles(t *testing.T, dir string, want ...string) {
	t.Helper()
	var got []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			got = append(got, filepath.ToSlash(rel))
		}
		return nil
	})
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("files under root: got %q, want %q", got, want)
	}
}

func TestLinkKeepsTheFileUnderBothPaths(t *testing.T) {
	s, dir := newService(t)
	if err := s.Store(t.Context(), "uncataloged/a.epub", strings.NewReader("capitu")); err != nil {
		t.Fatalf("Store: %v", err)
	}

	if err := s.Link(t.Context(), "uncataloged/a.epub", "Machado de Assis/Dom Casmurro/Dom Casmurro.epub"); err != nil {
		t.Fatalf("Link: %v", err)
	}

	assertOnlyFiles(t, dir, "Machado de Assis/Dom Casmurro/Dom Casmurro.epub", "uncataloged/a.epub")
	got, _ := os.ReadFile(filepath.Join(dir, "Machado de Assis", "Dom Casmurro", "Dom Casmurro.epub"))
	if string(got) != "capitu" {
		t.Errorf("got %q, want %q", got, "capitu")
	}
}

func TestLinkNeverOverwrites(t *testing.T) {
	s, dir := newService(t)
	for path, content := range map[string]string{"a.epub": "first", "b.epub": "second"} {
		if err := s.Store(t.Context(), path, strings.NewReader(content)); err != nil {
			t.Fatalf("Store: %v", err)
		}
	}

	if err := s.Link(t.Context(), "a.epub", "b.epub"); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("got %v, want fs.ErrExist", err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "b.epub"))
	if string(got) != "second" {
		t.Errorf("got %q, want the existing contents kept", got)
	}
}

func TestLinkOfAMissingFileLeavesNothingBehind(t *testing.T) {
	s, dir := newService(t)

	if err := s.Link(t.Context(), "missing.epub", "Machado de Assis/Helena/Helena.epub"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v, want fs.ErrNotExist", err)
	}
	assertNoDir(t, filepath.Join(dir, "Machado de Assis"))
}

func TestLinkRejectsPathsOutsideRoot(t *testing.T) {
	s, _ := newService(t)
	if err := s.Store(t.Context(), "a.epub", strings.NewReader("x")); err != nil {
		t.Fatalf("Store: %v", err)
	}

	if err := s.Link(t.Context(), "a.epub", "../escaped.epub"); err == nil {
		t.Fatal("Link outside the root succeeded")
	}
}
