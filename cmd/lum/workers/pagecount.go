package workers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"charm.land/log/v2"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"lum/ent"
	"lum/ent/file"
	"lum/internal/application/uow"
	"lum/internal/domain/documents"
)

// QueuePages counts pages one file at a time, since each count reads a whole
// file.
const QueuePages = "pages"

// pageCountBatch is how many Files are listed at once, however many the
// library holds.
const pageCountBatch = 100

// PageCountArgs names the File whose pages to count, or none to count those
// of every File never counted, such as those stored before lum counted them.
type PageCountArgs struct {
	FileId uuid.UUID `json:"file_id"`
}

func (PageCountArgs) Kind() string {
	return "page_count"
}

// A finished count does not stop the next, because each start may find files
// the last one could not open.
func (PageCountArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue: QueuePages,
		UniqueOpts: river.UniqueOpts{
			ByArgs: true,
			ByState: []rivertype.JobState{
				rivertype.JobStateAvailable,
				rivertype.JobStatePending,
				rivertype.JobStateRetryable,
				rivertype.JobStateRunning,
				rivertype.JobStateScheduled,
			},
		},
	}
}

// EnqueuePageCount returns a function that schedules the count of a File's
// pages in the transaction of the unit of work in ctx, so the job exists
// exactly when the upload that stored it commits.
func EnqueuePageCount(inserter *river.Client[*sql.Tx]) func(context.Context, uuid.UUID) error {
	return func(ctx context.Context, fileId uuid.UUID) error {
		transaction, err := uow.Transaction(ctx)
		if err != nil {
			return err
		}
		_, err = inserter.InsertTx(ctx, transaction, PageCountArgs{FileId: fileId}, nil)
		return err
	}
}

// PageCountWorker counts the pages of stored Files, so a list of documents
// knows how thick each book is without opening any.
type PageCountWorker struct {
	river.WorkerDefaults[PageCountArgs]
	uow     *uow.Manager
	storage documents.StorageService
	formats map[string]documents.PublicationFormat
}

func NewPageCountWorker(uow *uow.Manager, storage documents.StorageService, formats map[string]documents.PublicationFormat) *PageCountWorker {
	return &PageCountWorker{uow: uow, storage: storage, formats: formats}
}

// A count of the whole library takes as long as the library is large.
func (w *PageCountWorker) Timeout(*river.Job[PageCountArgs]) time.Duration {
	return -1
}

// Work reads the files outside any transaction, since a large one is slow. A
// file that cannot be opened is left for the next start instead of holding
// back the others.
func (w *PageCountWorker) Work(ctx context.Context, job *river.Job[PageCountArgs]) error {
	after := uuid.Nil
	for {
		files, err := w.uncounted(ctx, job.Args.FileId, after)
		if err != nil {
			return err
		}
		for _, f := range files {
			pages, err := w.pagesOf(ctx, f)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				log.Warnf("failed to count the pages of file %s: %v", f.ID, err)
				continue
			}
			if err := w.save(ctx, f.ID, pages); err != nil {
				return err
			}
		}
		if len(files) < pageCountBatch {
			return nil
		}
		after = files[len(files)-1].ID
	}
}

func (w *PageCountWorker) uncounted(ctx context.Context, only, after uuid.UUID) ([]*ent.File, error) {
	var files []*ent.File
	err := w.uow.Read(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		query := client.File.Query().Where(file.PagesIsNil(), file.IDGT(after))
		if only != uuid.Nil {
			query.Where(file.ID(only))
		}
		files, err = query.Order(file.ByID()).Limit(pageCountBatch).All(ctx)
		return err
	})
	return files, err
}

// pagesOf answers zero for a file its format cannot read, which counting
// again would not change.
func (w *PageCountWorker) pagesOf(ctx context.Context, f *ent.File) (int, error) {
	format, ok := w.formats[f.MediaType]
	if !ok {
		return 0, nil
	}
	stored, err := w.storage.Open(ctx, f.Path)
	if err != nil {
		return 0, fmt.Errorf("opening the file: %w", err)
	}
	defer stored.Close()
	publication, err := format.Publication(ctx, stored, f.Size)
	if errors.Is(err, documents.ErrUnreadable) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return publication.Pages(), nil
}

// The File may have been deleted, with its last Document, while it was read.
func (w *PageCountWorker) save(ctx context.Context, fileId uuid.UUID, pages int) error {
	return w.uow.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		return client.File.Update().Where(file.ID(fileId)).SetPages(pages).Exec(ctx)
	})
}
