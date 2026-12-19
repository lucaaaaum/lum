package workers

import (
	"context"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"lum/ent/file"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/uow"
	"lum/internal/domain/documents"
)

// QueueLibrary moves files one job at a time, so arrangements never race
// each other over the same paths.
const QueueLibrary = "library"

// arrangementBatch is how many Files one write unit arranges, so uploads keep
// committing while the whole library is rearranged.
const arrangementBatch = 100

type LibraryArrangementArgs struct{}

func (LibraryArrangementArgs) Kind() string {
	return "library_arrangement"
}

// One arrangement waiting or running is enough, since it reads the settings
// when it runs. A finished one does not stop the next, because each start may
// bring another template.
func (LibraryArrangementArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue: QueueLibrary,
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

// LibraryArrangementWorker moves every File to where the library settings
// place it, for files stored before the layout existed or under another
// template. Files already in place are left alone, so running it on every
// start costs only the reading.
type LibraryArrangementWorker struct {
	river.WorkerDefaults[LibraryArrangementArgs]
	uow     *uow.Manager
	storage documents.StorageService
	library documents.LibrarySettings
}

func NewLibraryArrangementWorker(uow *uow.Manager, storage documents.StorageService, library documents.LibrarySettings) *LibraryArrangementWorker {
	return &LibraryArrangementWorker{uow: uow, storage: storage, library: library}
}

func (w *LibraryArrangementWorker) Work(ctx context.Context, job *river.Job[LibraryArrangementArgs]) error {
	after := uuid.Nil
	for {
		var arranged []uuid.UUID
		err := w.uow.Write(ctx, func(ctx context.Context) error {
			client, err := uow.Client(ctx)
			if err != nil {
				return err
			}
			arranged, err = client.File.Query().
				Where(file.IDGT(after)).
				Order(file.ByID()).
				Limit(arrangementBatch).
				IDs(ctx)
			if err != nil {
				return err
			}
			for _, id := range arranged {
				if err := appdocuments.Arrange(ctx, client, w.storage, w.library, id); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil || len(arranged) < arrangementBatch {
			return err
		}
		after = arranged[len(arranged)-1]
	}
}
