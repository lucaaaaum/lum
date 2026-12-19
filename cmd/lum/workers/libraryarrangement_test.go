package workers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"lum/internal/domain/documents"
	"lum/internal/infra/documents/filesystem"
)

func TestLibraryArrangementMovesEveryFileUnderTheTemplate(t *testing.T) {
	manager, client := openManager(t)
	ctx := context.Background()
	m := catalogDomCasmurro(t, client)
	dir := t.TempDir()
	storage, err := filesystem.NewFilesystemStorageService(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { storage.Close() })
	files := arrangementBatch + 1
	for i := range files {
		path := fmt.Sprintf("uncataloged/%03d.epub", i)
		if err := storage.Store(ctx, path, strings.NewReader(path)); err != nil {
			t.Fatal(err)
		}
		f := client.File.Create().
			SetPath(path).
			SetSha256(fmt.Sprintf("%064x", i)).
			SetSize(1).
			SetMediaType("application/epub+zip").
			SaveX(ctx)
		client.Document.Create().SetFile(f).SetManifestation(m).SaveX(ctx)
	}
	template, err := documents.ParsePathTemplate("{work}/{title}")
	if err != nil {
		t.Fatal(err)
	}
	library := documents.LibrarySettings{Layout: documents.LibraryOrganized, Template: template}
	job := &river.Job[LibraryArrangementArgs]{JobRow: &rivertype.JobRow{}}

	if err := NewLibraryArrangementWorker(manager, storage, library).Work(ctx, job); err != nil {
		t.Fatalf("Work: %v", err)
	}

	entries, err := os.ReadDir(filepath.Join(dir, "Dom Casmurro"))
	if err != nil || len(entries) != files {
		t.Fatalf("Dom Casmurro/ holds %d files (%v), want %d", len(entries), err, files)
	}
	if _, err := os.Stat(filepath.Join(dir, "uncataloged")); !os.IsNotExist(err) {
		t.Errorf("uncataloged/ is still there (%v)", err)
	}
	if left := client.File.Query().CountX(ctx); left != files {
		t.Errorf("%d File rows, want %d", left, files)
	}
}
