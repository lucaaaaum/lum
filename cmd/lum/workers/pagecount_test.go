package workers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"lum/ent"
	"lum/internal/application/uow"
	"lum/internal/domain/documents"
	"lum/internal/infra/documents/filesystem"
)

// bookOfPages is a format whose files hold one page per byte.
type bookOfPages struct {
	documents.PublicationFormat
	err error
}

func (b bookOfPages) Publication(_ context.Context, _ io.ReaderAt, size int64) (*documents.Publication, error) {
	if b.err != nil {
		return nil, b.err
	}
	return &documents.Publication{Layout: documents.LayoutFixed, ReadingOrder: make([]documents.Unit, size)}, nil
}

func openStorage(t *testing.T) documents.StorageService {
	t.Helper()
	storage, err := filesystem.NewFilesystemStorageService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { storage.Close() })
	return storage
}

func storeFile(t *testing.T, client *ent.Client, storage documents.StorageService, number int, mediaType string) *ent.File {
	t.Helper()
	path := fmt.Sprintf("uncataloged/%03d", number)
	if err := storage.Store(t.Context(), path, strings.NewReader("page")); err != nil {
		t.Fatal(err)
	}
	return client.File.Create().
		SetPath(path).
		SetSha256(fmt.Sprintf("%064x", number)).
		SetSize(4).
		SetMediaType(mediaType).
		SaveX(t.Context())
}

func countOf(fileId uuid.UUID) *river.Job[PageCountArgs] {
	return &river.Job[PageCountArgs]{JobRow: &rivertype.JobRow{}, Args: PageCountArgs{FileId: fileId}}
}

func TestPagesOfEveryFileNeverCountedAreCounted(t *testing.T) {
	manager, client := openManager(t)
	storage := openStorage(t)
	files := pageCountBatch + 1
	for i := range files {
		storeFile(t, client, storage, i, "application/pdf")
	}
	counted := storeFile(t, client, storage, files, "application/pdf").Update().SetPages(300).SaveX(t.Context())
	missing := client.File.Create().SetPath("lost").SetSha256(strings.Repeat("f", 64)).SetSize(4).SetMediaType("application/pdf").SaveX(t.Context())
	formats := map[string]documents.PublicationFormat{"application/pdf": bookOfPages{}}

	if err := NewPageCountWorker(manager, storage, formats).Work(t.Context(), countOf(uuid.Nil)); err != nil {
		t.Fatalf("Work: %v", err)
	}

	four := 0
	for _, f := range client.File.Query().AllX(t.Context()) {
		if f.Pages != nil && *f.Pages == 4 {
			four++
		}
	}
	if four != files {
		t.Errorf("%d files have their pages counted, want %d", four, files)
	}
	if got := client.File.GetX(t.Context(), counted.ID).Pages; got == nil || *got != 300 {
		t.Errorf("pages = %v, want those already counted kept", got)
	}
	if got := client.File.GetX(t.Context(), missing.ID).Pages; got != nil {
		t.Errorf("pages = %d, want a file that cannot be opened left for the next start", *got)
	}
}

func TestPagesOfOneFileAreCounted(t *testing.T) {
	broken := errors.New("the disk failed")
	for name, test := range map[string]struct {
		mediaType string
		err       error
		want      int
	}{
		"readable":         {"application/pdf", nil, 4},
		"unreadable":       {"application/pdf", documents.ErrUnreadable, 0},
		"no reader for it": {"text/plain", nil, 0},
		"failing to read":  {"application/pdf", broken, -1},
	} {
		t.Run(name, func(t *testing.T) {
			manager, client := openManager(t)
			storage := openStorage(t)
			asked, other := storeFile(t, client, storage, 1, test.mediaType), storeFile(t, client, storage, 2, test.mediaType)
			worker := NewPageCountWorker(manager, storage, map[string]documents.PublicationFormat{"application/pdf": bookOfPages{err: test.err}})

			if err := worker.Work(t.Context(), countOf(asked.ID)); err != nil {
				t.Fatalf("Work: %v", err)
			}

			got := -1
			if pages := client.File.GetX(t.Context(), asked.ID).Pages; pages != nil {
				got = *pages
			}
			if got != test.want {
				t.Errorf("pages = %d, want %d (-1 for not counted)", got, test.want)
			}
			if client.File.GetX(t.Context(), other.ID).Pages != nil {
				t.Error("another file was counted too")
			}
		})
	}
}

func TestACountStopsWithItsContext(t *testing.T) {
	manager, client := openManager(t)
	storage := openStorage(t)
	f := storeFile(t, client, storage, 1, "application/pdf")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	worker := NewPageCountWorker(manager, storage, nil)
	if err := worker.Work(ctx, countOf(f.ID)); !errors.Is(err, context.Canceled) {
		t.Errorf("Work = %v, want context.Canceled", err)
	}
	if worker.Timeout(nil) >= 0 {
		t.Error("the count of a whole library has a time limit")
	}
}

func TestTheCountIsScheduledOnceWithItsUnitOfWork(t *testing.T) {
	db, inserter := openJobQueue(t)
	enqueue := EnqueuePageCount(inserter)
	fileId := uuid.New()
	for range 2 {
		if err := uow.NewManager(db).Write(t.Context(), func(ctx context.Context) error { return enqueue(ctx, fileId) }); err != nil {
			t.Fatalf("enqueue: %v", err)
		}
	}
	if got := countJobs(t, db, PageCountArgs{}.Kind(), QueuePages); got != 1 {
		t.Errorf("counts = %d, want one per file", got)
	}
	if err := enqueue(t.Context(), fileId); err == nil {
		t.Error("enqueue outside a unit of work succeeded, want an error")
	}
}
