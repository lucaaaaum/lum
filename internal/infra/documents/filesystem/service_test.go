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
