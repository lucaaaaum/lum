package workers

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"lum/ent/file"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/documents"
)

// QueueLibrary moves files one job at a time, so arrangements never race
// each other over the same paths.
const QueueLibrary = "library"

// arrangementBatch is how many Files one write unit arranges, so uploads keep
// committing while the whole library is rearranged.
const arrangementBatch = 100

// LibraryArrangementArgs names the library settings the arrangement was
// scheduled for. The worker reads the settings in force instead, but they
// keep the job unique per settings: a change made while an arrangement runs
// schedules another, which moves again the files the first passed.
type LibraryArrangementArgs struct {
	Layout   documents.LibraryLayout `json:"layout"`
	Template string                  `json:"template"`
}

func ArrangementOf(library documents.LibrarySettings) LibraryArrangementArgs {
	return LibraryArrangementArgs{Layout: library.Layout, Template: library.Template.String()}
}

func (LibraryArrangementArgs) Kind() string {
	return "library_arrangement"
}

// One arrangement waiting or running per settings is enough, since it reads
// the settings when it runs. A finished one does not stop the next, because
// each start may bring other settings.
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

// EnqueueLibraryArrangement returns a function that schedules the arrangement
// of the whole library under new settings in the transaction of the unit of
// work in ctx, so it runs exactly when the change that moves files commits.
func EnqueueLibraryArrangement(inserter *river.Client[*sql.Tx]) func(context.Context, documents.LibrarySettings) error {
	return func(ctx context.Context, library documents.LibrarySettings) error {
		transaction, err := uow.Transaction(ctx)
		if err != nil {
			return err
		}
		_, err = inserter.InsertTx(ctx, transaction, ArrangementOf(library), nil)
		return err
	}
}

// LibraryArrangementWorker moves every File to where the library settings in
// force place it, for files stored before the layout existed or under another
// template. Files already in place are left alone, so running it on every
// start costs only the reading.
type LibraryArrangementWorker struct {
	river.WorkerDefaults[LibraryArrangementArgs]
	uow        *uow.Manager
	storage    documents.StorageService
	configured system.Configured
}

func NewLibraryArrangementWorker(uow *uow.Manager, storage documents.StorageService, configured system.Configured) *LibraryArrangementWorker {
	return &LibraryArrangementWorker{uow: uow, storage: storage, configured: configured}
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
			settings, err := system.Current(ctx, client, w.configured)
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
				if err := appdocuments.Arrange(ctx, client, w.storage, settings.Library, id); err != nil {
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
