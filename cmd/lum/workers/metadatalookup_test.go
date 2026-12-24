package workers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riversqlite"
	"github.com/riverqueue/river/rivertype"
	_ "modernc.org/sqlite"

	"lum/ent"
	_ "lum/ent/runtime"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/documents"
	"lum/internal/infra/database"
	"lum/internal/infra/documents/filesystem"
)

type fakeSource struct {
	meta    *documents.Metadata
	err     error
	queries []documents.MetadataQuery
}

func (s *fakeSource) Lookup(_ context.Context, query documents.MetadataQuery) (*documents.Metadata, error) {
	s.queries = append(s.queries, query)
	return s.meta, s.err
}

func openManager(t *testing.T) (*uow.Manager, *ent.Client) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	if err := client.Schema.Create(context.Background()); err != nil {
		t.Fatal(err)
	}
	return uow.NewManager(db), client
}

func catalogDomCasmurro(t *testing.T, client *ent.Client) *ent.Manifestation {
	t.Helper()
	m, err := appdocuments.Catalog(context.Background(), client, documents.Metadata{
		Titles:      []string{"Dom Casmurro"},
		Identifiers: []documents.Identifier{{Scheme: "isbn", Value: "9780000000002"}},
	})
	if err != nil || m == nil {
		t.Fatalf("Catalog = %v, %v", m, err)
	}
	return m
}

func job(manifestationId [16]byte) *river.Job[MetadataLookupArgs] {
	return &river.Job[MetadataLookupArgs]{JobRow: &rivertype.JobRow{}, Args: MetadataLookupArgs{ManifestationId: manifestationId}}
}

func openJobQueue(t *testing.T) (*sql.DB, *river.Client[*sql.Tx]) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lum.db")
	if err := database.Migrate(path); err != nil {
		t.Fatal(err)
	}
	if err := database.MigrateJobs(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	inserter, err := river.NewClient(riversqlite.New(db), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return db, inserter
}

func countJobs(t *testing.T, db *sql.DB, kind, queue string) int {
	t.Helper()
	var count int
	if err := db.QueryRow("SELECT count(*) FROM river_job WHERE kind = ? AND queue = ?", kind, queue).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestTheLookupIsScheduledOnceWithItsUnitOfWork(t *testing.T) {
	ctx := context.Background()
	db, inserter := openJobQueue(t)
	enqueue := EnqueueMetadataLookup(inserter)
	manager := uow.NewManager(db)
	jobs := func() int { return countJobs(t, db, MetadataLookupArgs{}.Kind(), QueueMetadata) }

	committed, rolledBack := uuid.New(), uuid.New()
	for range 2 {
		if err := manager.Write(ctx, func(ctx context.Context) error { return enqueue(ctx, committed) }); err != nil {
			t.Fatalf("enqueue: %v", err)
		}
	}
	failure := errors.New("the upload failed")
	err := manager.Write(ctx, func(ctx context.Context) error {
		if err := enqueue(ctx, rolledBack); err != nil {
			return err
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatalf("Write = %v, want the upload's failure", err)
	}
	if got := jobs(); got != 1 {
		t.Errorf("jobs = %d, want one for the committed upload, however often it was scheduled", got)
	}

	if err := enqueue(ctx, uuid.New()); err == nil {
		t.Error("enqueue outside a unit of work succeeded, want an error")
	}
}

// lookupWorker asks sources in the order given, as the settings in force
// list them.
func lookupWorker(manager *uow.Manager, storage documents.StorageService, library documents.LibrarySettings, sources ...documents.MetadataSource) *MetadataLookupWorker {
	known := map[documents.MetadataSourceName]documents.MetadataSource{}
	var names []documents.MetadataSourceName
	for i, source := range sources {
		name := documents.MetadataSourceName(fmt.Sprintf("source%d", i))
		known[name] = source
		names = append(names, name)
	}
	configured := system.Configured{Settings: system.Settings{Library: library, MetadataSources: names}}
	return NewMetadataLookupWorker(manager, known, storage, configured)
}

func TestWorkFillsInFromTheSourcesInOrder(t *testing.T) {
	manager, client := openManager(t)
	m := catalogDomCasmurro(t, client)
	first := &fakeSource{meta: &documents.Metadata{Subtitle: "Romance"}}
	second := &fakeSource{meta: &documents.Metadata{Subtitle: "Ignored", Description: "A story about Capitu."}}

	if err := lookupWorker(manager, nil, documents.LibrarySettings{Layout: documents.LibraryFlat}, first, second).Work(context.Background(), job(m.ID)); err != nil {
		t.Fatalf("Work: %v", err)
	}

	m = client.Manifestation.GetX(context.Background(), m.ID)
	if m.Subtitle != "Romance" || m.Description != "A story about Capitu." || m.DescriptionSource != "source1" {
		t.Errorf("manifestation = %q / %q from %q", m.Subtitle, m.Description, m.DescriptionSource)
	}
	if first.queries[0] != (documents.MetadataQuery{ISBN: "9780000000002"}) {
		t.Errorf("query = %+v, want only the ISBN", first.queries[0])
	}
}

func TestWorkCancelsWhenNoSourceKnowsThePublication(t *testing.T) {
	manager, client := openManager(t)
	m := catalogDomCasmurro(t, client)
	source := &fakeSource{err: documents.ErrNotFound}

	err := lookupWorker(manager, nil, documents.LibrarySettings{Layout: documents.LibraryFlat}, source).Work(context.Background(), job(m.ID))

	var cancel *rivertype.JobCancelError
	if !errors.As(err, &cancel) {
		t.Errorf("Work error = %v, want a cancellation", err)
	}
}

func TestWorkRetriesWhenASourceFails(t *testing.T) {
	manager, client := openManager(t)
	m := catalogDomCasmurro(t, client)
	failure := errors.New("unavailable")

	err := lookupWorker(manager, nil, documents.LibrarySettings{Layout: documents.LibraryFlat}, &fakeSource{err: failure}).Work(context.Background(), job(m.ID))

	var cancel *rivertype.JobCancelError
	if !errors.Is(err, failure) || errors.As(err, &cancel) {
		t.Errorf("Work error = %v, want the failure, to retry", err)
	}
}

func TestWorkSkipsADeletedManifestation(t *testing.T) {
	manager, _ := openManager(t)
	source := &fakeSource{meta: &documents.Metadata{}}

	if err := lookupWorker(manager, nil, documents.LibrarySettings{Layout: documents.LibraryFlat}, source).Work(context.Background(), job([16]byte{1})); err != nil {
		t.Errorf("Work error = %v, want none", err)
	}
	if len(source.queries) != 0 {
		t.Error("looked up a manifestation that no longer exists")
	}
}

func TestWorkArrangesTheFilesWhatItFillsInMoves(t *testing.T) {
	manager, client := openManager(t)
	ctx := context.Background()
	m := catalogDomCasmurro(t, client)
	dir := t.TempDir()
	storage, err := filesystem.NewFilesystemStorageService(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { storage.Close() })
	if err := storage.Store(ctx, "Various/Dom Casmurro/Dom Casmurro.epub", strings.NewReader("capitu")); err != nil {
		t.Fatal(err)
	}
	f := client.File.Create().
		SetPath("Various/Dom Casmurro/Dom Casmurro.epub").
		SetSha256(strings.Repeat("a", 64)).
		SetSize(6).
		SetMediaType("application/epub+zip").
		SaveX(ctx)
	client.Document.Create().SetFile(f).SetManifestation(m).SaveX(ctx)
	source := &fakeSource{meta: &documents.Metadata{
		Contributors: []documents.Contributor{{Name: "Machado de Assis", Roles: []documents.Role{{Value: "aut"}}, Creator: true}},
	}}

	if err := lookupWorker(manager, storage, documents.LibrarySettings{Layout: documents.LibraryOrganized, Template: documents.DefaultPathTemplate()}, source).Work(ctx, job(m.ID)); err != nil {
		t.Fatalf("Work: %v", err)
	}

	want := "Machado de Assis/Dom Casmurro/Dom Casmurro.epub"
	if got := client.File.GetX(ctx, f.ID).Path; got != want {
		t.Errorf("File.path = %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "Various")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the old directory is still there (%v)", err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(want))); err != nil || string(got) != "capitu" {
		t.Errorf("new path holds %q, %v", got, err)
	}
}

func TestWorkAsksOnlyTheSourcesInForce(t *testing.T) {
	manager, client := openManager(t)
	m := catalogDomCasmurro(t, client)
	source := &fakeSource{meta: &documents.Metadata{Description: "A story about Capitu."}}
	worker := lookupWorker(manager, nil, documents.LibrarySettings{Layout: documents.LibraryFlat}, source)
	if _, err := system.Update(context.Background(), client, worker.configured, system.Changes{MetadataSources: &[]documents.MetadataSourceName{}}); err != nil {
		t.Fatal(err)
	}

	err := worker.Work(context.Background(), job(m.ID))

	var cancel *rivertype.JobCancelError
	if !errors.As(err, &cancel) {
		t.Errorf("Work error = %v, want a cancellation once lookups are off", err)
	}
	if len(source.queries) != 0 {
		t.Errorf("the source was asked %d times, want none once lookups are off", len(source.queries))
	}
}
