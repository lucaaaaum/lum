// Package workers holds lum's background jobs, run by River.
package workers

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"lum/ent"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/documents"
)

// QueueMetadata runs lookups one at a time, so lum never floods the external
// catalogs it queries.
const QueueMetadata = "metadata"

type MetadataLookupArgs struct {
	ManifestationId uuid.UUID `json:"manifestation_id"`
}

func (MetadataLookupArgs) Kind() string {
	return "metadata_lookup"
}

// A Manifestation is looked up once: another upload of the same edition
// would only ask the sources the same question again.
func (MetadataLookupArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:      QueueMetadata,
		UniqueOpts: river.UniqueOpts{ByArgs: true},
	}
}

// EnqueueMetadataLookup returns a function that schedules the lookup of a
// Manifestation in the transaction of the unit of work in ctx, so the job
// exists exactly when the upload that cataloged it commits.
func EnqueueMetadataLookup(inserter *river.Client[*sql.Tx]) func(context.Context, uuid.UUID) error {
	return func(ctx context.Context, manifestationId uuid.UUID) error {
		transaction, err := uow.Transaction(ctx)
		if err != nil {
			return err
		}
		_, err = inserter.InsertTx(ctx, transaction, MetadataLookupArgs{ManifestationId: manifestationId}, nil)
		return err
	}
}

// MetadataLookupWorker fills in what a Manifestation, its Expression and its
// Work lack from the external sources the settings in force list, asked in
// order of preference. What it fills in can change where their files belong,
// so it arranges them too.
type MetadataLookupWorker struct {
	river.WorkerDefaults[MetadataLookupArgs]
	uow        *uow.Manager
	sources    map[documents.MetadataSourceName]documents.MetadataSource
	storage    documents.StorageService
	configured system.Configured
}

// NewMetadataLookupWorker takes every source lum knows; each job asks only
// those the settings in force list.
func NewMetadataLookupWorker(uow *uow.Manager, sources map[documents.MetadataSourceName]documents.MetadataSource, storage documents.StorageService, configured system.Configured) *MetadataLookupWorker {
	return &MetadataLookupWorker{uow: uow, sources: sources, storage: storage, configured: configured}
}

// Work keeps the lookups outside any transaction, since they are slow and can
// hang, and filling only empty fields makes a retried job harmless. A job left
// over from before every source was turned off is cancelled, as when no
// source knows the publication.
func (w *MetadataLookupWorker) Work(ctx context.Context, job *river.Job[MetadataLookupArgs]) error {
	var query documents.MetadataQuery
	var sources []namedSource
	err := w.uow.Read(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		settings, err := system.Current(ctx, client, w.configured)
		if err != nil {
			return err
		}
		for _, name := range settings.MetadataSources {
			if source, ok := w.sources[name]; ok {
				sources = append(sources, namedSource{name, source})
			}
		}
		query, err = appdocuments.LookupQuery(ctx, client, job.Args.ManifestationId)
		return err
	})
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	found, err := lookup(ctx, sources, query)
	if errors.Is(err, documents.ErrNotFound) {
		return river.JobCancel(err)
	}
	if err != nil {
		return err
	}

	err = w.uow.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		settings, err := system.Current(ctx, client, w.configured)
		if err != nil {
			return err
		}
		if err := appdocuments.Enrich(ctx, client, job.Args.ManifestationId, found); err != nil {
			return err
		}
		return appdocuments.ArrangeFilesOfWorks(ctx, client, w.storage, settings.Library, job.Args.ManifestationId)
	})
	if ent.IsNotFound(err) {
		return nil
	}
	return err
}

type namedSource struct {
	name documents.MetadataSourceName
	documents.MetadataSource
}

// lookup asks each source in turn, each filling only what the ones before it
// left empty, and stops once nothing is missing.
func lookup(ctx context.Context, sources []namedSource, query documents.MetadataQuery) (documents.Metadata, error) {
	var merged documents.Metadata
	found := false
	for _, source := range sources {
		meta, err := source.Lookup(ctx, query)
		if errors.Is(err, documents.ErrNotFound) {
			continue
		}
		if err != nil {
			return documents.Metadata{}, err
		}
		found = true
		meta.DescriptionSource = documents.DescriptionSource(source.name)
		meta.WorkDescriptionSource = documents.DescriptionSource(source.name)
		merged.FillMissingProperties(*meta)
		if !merged.HasMissingProperties() {
			break
		}
	}
	if !found {
		return documents.Metadata{}, documents.ErrNotFound
	}
	return merged, nil
}
