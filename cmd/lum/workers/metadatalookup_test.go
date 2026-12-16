package workers

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	_ "modernc.org/sqlite"

	"lum/ent"
	_ "lum/ent/runtime"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/uow"
	"lum/internal/domain/documents"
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

func TestWorkFillsInFromTheSourcesInOrder(t *testing.T) {
	manager, client := openManager(t)
	m := catalogDomCasmurro(t, client)
	first := &fakeSource{meta: &documents.Metadata{Subtitle: "Romance"}}
	second := &fakeSource{meta: &documents.Metadata{Subtitle: "Ignored", Description: "A story about Capitu."}}

	if err := NewMetadataLookupWorker(manager, []documents.MetadataSource{first, second}).Work(context.Background(), job(m.ID)); err != nil {
		t.Fatalf("Work: %v", err)
	}

	m = client.Manifestation.GetX(context.Background(), m.ID)
	if m.Subtitle != "Romance" || m.Description != "A story about Capitu." {
		t.Errorf("manifestation = %q / %q", m.Subtitle, m.Description)
	}
	if first.queries[0] != (documents.MetadataQuery{ISBN: "9780000000002"}) {
		t.Errorf("query = %+v, want only the ISBN", first.queries[0])
	}
}

func TestWorkCancelsWhenNoSourceKnowsThePublication(t *testing.T) {
	manager, client := openManager(t)
	m := catalogDomCasmurro(t, client)
	source := &fakeSource{err: documents.ErrNotFound}

	err := NewMetadataLookupWorker(manager, []documents.MetadataSource{source}).Work(context.Background(), job(m.ID))

	var cancel *rivertype.JobCancelError
	if !errors.As(err, &cancel) {
		t.Errorf("Work error = %v, want a cancellation", err)
	}
}

func TestWorkRetriesWhenASourceFails(t *testing.T) {
	manager, client := openManager(t)
	m := catalogDomCasmurro(t, client)
	failure := errors.New("unavailable")

	err := NewMetadataLookupWorker(manager, []documents.MetadataSource{&fakeSource{err: failure}}).Work(context.Background(), job(m.ID))

	var cancel *rivertype.JobCancelError
	if !errors.Is(err, failure) || errors.As(err, &cancel) {
		t.Errorf("Work error = %v, want the failure, to retry", err)
	}
}

func TestWorkSkipsADeletedManifestation(t *testing.T) {
	manager, _ := openManager(t)
	source := &fakeSource{meta: &documents.Metadata{}}

	if err := NewMetadataLookupWorker(manager, []documents.MetadataSource{source}).Work(context.Background(), job([16]byte{1})); err != nil {
		t.Errorf("Work error = %v, want none", err)
	}
	if len(source.queries) != 0 {
		t.Error("looked up a manifestation that no longer exists")
	}
}
