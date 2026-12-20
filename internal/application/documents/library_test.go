package documents

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/manifestation"
	"lum/internal/application/uow"
	"lum/internal/domain/catalog"
	documentsdomain "lum/internal/domain/documents"
)

func authorCredit(name string) *ent.WorkContribution {
	return &ent.WorkContribution{Role: catalog.WorkRoleAuthor, Edges: ent.WorkContributionEdges{Agent: &ent.Agent{Name: name}}}
}

func editionCredit(role catalog.ManifestationRole, name string) *ent.ManifestationContribution {
	return &ent.ManifestationContribution{Role: role, Edges: ent.ManifestationContributionEdges{Agent: &ent.Agent{Name: name}}}
}

func textOf(language string, w *ent.Work) *ent.Expression {
	return &ent.Expression{Language: language, Edges: ent.ExpressionEdges{Work: w}}
}

func TestLibraryPlace(t *testing.T) {
	domCasmurro := &ent.Work{ID: uuid.New(), Title: "Dom Casmurro", Edges: ent.WorkEdges{Contributions: []*ent.WorkContribution{authorCredit("Machado de Assis")}}}
	helena := &ent.Work{ID: uuid.New(), Title: "Helena", Edges: ent.WorkEdges{Contributions: []*ent.WorkContribution{authorCredit("Machado de Assis")}}}
	goodOmens := &ent.Work{ID: uuid.New(), Title: "Good Omens", Edges: ent.WorkEdges{Contributions: []*ent.WorkContribution{authorCredit("Neil Gaiman"), authorCredit("Terry Pratchett")}}}
	contos := &ent.Work{ID: uuid.New(), Title: "Contos Fluminenses"}
	tests := []struct {
		name string
		m    *ent.Manifestation
		want string
	}{
		{
			name: "edition with language, publisher and year",
			m: &ent.Manifestation{Title: "Dom Casmurro", PublicationDate: "1899?", Edges: ent.ManifestationEdges{
				Expressions:   []*ent.Expression{textOf("pt", domCasmurro)},
				Contributions: []*ent.ManifestationContribution{editionCredit(catalog.ManifestationRolePublisher, "Garnier")},
			}},
			want: "Machado de Assis/Dom Casmurro/Dom Casmurro (pt, Garnier, 1899).epub",
		},
		{
			name: "translation under another title",
			m:    &ent.Manifestation{Title: "The Posthumous Memoirs", Edges: ent.ManifestationEdges{Expressions: []*ent.Expression{textOf("en", domCasmurro)}}},
			want: "Machado de Assis/Dom Casmurro/The Posthumous Memoirs (en).epub",
		},
		{
			name: "first of several authors, undetermined language",
			m:    &ent.Manifestation{Title: "Good Omens", Edges: ent.ManifestationEdges{Expressions: []*ent.Expression{textOf("und", goodOmens)}}},
			want: "Neil Gaiman/Good Omens/Good Omens.epub",
		},
		{
			name: "part of a multipart edition",
			m:    &ent.Manifestation{Title: "Dom Casmurro", PartNumber: "Volume 1", PartName: "Capitu", Edges: ent.ManifestationEdges{Expressions: []*ent.Expression{textOf("pt", domCasmurro)}}},
			want: "Machado de Assis/Dom Casmurro/Dom Casmurro. Volume 1. Capitu (pt).epub",
		},
		{
			name: "omnibus of several works",
			m: &ent.Manifestation{Title: "Romances", PublicationDate: "../1900", Edges: ent.ManifestationEdges{
				Expressions: []*ent.Expression{textOf("pt", domCasmurro), textOf("pt", helena)},
			}},
			want: "Machado de Assis/Romances/Romances (pt, 1900).epub",
		},
		{
			name: "anthology with a compiler",
			m: &ent.Manifestation{Title: "Contos Fluminenses", Edges: ent.ManifestationEdges{
				Expressions:   []*ent.Expression{textOf("pt", contos)},
				Contributions: []*ent.ManifestationContribution{editionCredit(catalog.ManifestationRoleEditorOfCompilation, "Ada Lovelace")},
			}},
			want: "Ada Lovelace/Contos Fluminenses/Contos Fluminenses (pt).epub",
		},
		{
			name: "no author nor compiler",
			m:    &ent.Manifestation{Title: "Contos Fluminenses", Edges: ent.ManifestationEdges{Expressions: []*ent.Expression{textOf("pt", contos)}}},
			want: "Various/Contos Fluminenses/Contos Fluminenses (pt).epub",
		},
		{
			name: "names unsafe on some file systems",
			m:    &ent.Manifestation{Title: "Quem é? A/B", Edges: ent.ManifestationEdges{Expressions: []*ent.Expression{textOf("pt", &ent.Work{Title: "..", Edges: ent.WorkEdges{Contributions: []*ent.WorkContribution{authorCredit("AC/DC")}}})}}},
			want: "AC_DC/Untitled/Quem é_ A_B (pt).epub",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := libraryPlaceOf(documentsdomain.DefaultPathTemplate(), pathValuesOf(tt.m), ".epub").path(1); got != tt.want {
				t.Errorf("path = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPublicationYear(t *testing.T) {
	tests := map[string]string{
		"":           "",
		"1899":       "1899",
		"1899-05-03": "1899",
		"1899?":      "1899",
		"156X":       "156X",
		"-0350":      "-0350",
		"1564/1616":  "1564",
		"../1616":    "1616",
		"/1616":      "1616",
		"Y170000002": "170000002",
	}
	for date, want := range tests {
		if got := publicationYear(date); got != want {
			t.Errorf("publicationYear(%q) = %q, want %q", date, got, want)
		}
	}
}

func TestLibraryPlaceHoldsItsNumberedCopies(t *testing.T) {
	place := libraryPlace{dir: "Machado de Assis/Dom Casmurro", stem: "Dom Casmurro (pt)", extension: ".epub"}
	tests := map[string]bool{
		"Machado de Assis/Dom Casmurro/Dom Casmurro (pt).epub":     true,
		"Machado de Assis/Dom Casmurro/Dom Casmurro (pt) (2).epub": true,
		"Machado de Assis/Dom Casmurro/Dom Casmurro (pt) (1).epub": false,
		"Machado de Assis/Dom Casmurro/Dom Casmurro (en).epub":     false,
		"Machado de Assis/Helena/Dom Casmurro (pt).epub":           false,
		"Machado de Assis/Dom Casmurro/Dom Casmurro (pt).pdf":      false,
		"uncataloged/0190b7f4-0000-7000-8000-000000000000.epub":    false,
	}
	for path, want := range tests {
		if got := place.holds(path); got != want {
			t.Errorf("holds(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestLongTitlesKeepTheCopyNumberAndExtension(t *testing.T) {
	place := libraryPlace{dir: "A/B", stem: strings.Repeat("á", 200), extension: ".epub"}
	got := place.path(12)
	name := strings.TrimPrefix(got, "A/B/")
	if len(name) > maxFileNameBytes || !strings.HasSuffix(name, " (12).epub") {
		t.Errorf("path(12) = %q (%d bytes)", got, len(name))
	}
	if !place.holds(got) {
		t.Errorf("holds(%q) = false", got)
	}
}

type memoryStorage struct {
	files map[string]string
	fail  error
}

func newMemoryStorage(paths ...string) *memoryStorage {
	s := &memoryStorage{files: map[string]string{}}
	for _, p := range paths {
		s.files[p] = p
	}
	return s
}

func (s *memoryStorage) Store(_ context.Context, path string, content io.Reader) error {
	if _, taken := s.files[path]; taken {
		return fs.ErrExist
	}
	b, err := io.ReadAll(content)
	s.files[path] = string(b)
	return err
}

func (s *memoryStorage) Open(_ context.Context, path string) (documentsdomain.StoredFile, error) {
	return nil, errors.ErrUnsupported
}

func (s *memoryStorage) Link(_ context.Context, path, newPath string) error {
	if s.fail != nil {
		return s.fail
	}
	content, found := s.files[path]
	if !found {
		return fs.ErrNotExist
	}
	if _, taken := s.files[newPath]; taken {
		return fs.ErrExist
	}
	s.files[newPath] = content
	return nil
}

func (s *memoryStorage) Delete(_ context.Context, path string) error {
	if _, found := s.files[path]; !found {
		return fs.ErrNotExist
	}
	delete(s.files, path)
	return nil
}

func (s *memoryStorage) paths() []string {
	return slices.Sorted(maps.Keys(s.files))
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

// storeDocument adds a File at path with a Document embodying m, or none
// when m is nil.
func storeDocument(t *testing.T, client *ent.Client, path string, m *ent.Manifestation) *ent.File {
	t.Helper()
	ctx := context.Background()
	f := client.File.Create().
		SetPath(path).
		SetSha256(strings.Repeat("0", 64-len(path)%64) + strings.Repeat("a", len(path)%64)).
		SetSize(1).
		SetMediaType("application/epub+zip").
		SaveX(ctx)
	create := client.Document.Create().SetFile(f)
	if m != nil {
		create.SetManifestation(m)
	}
	create.SaveX(ctx)
	return f
}

func catalogEdition(t *testing.T, client *ent.Client, meta documentsdomain.Metadata) *ent.Manifestation {
	t.Helper()
	m, err := Catalog(context.Background(), client, meta)
	if err != nil || m == nil {
		t.Fatalf("Catalog = %v, %v", m, err)
	}
	return m
}

var domCasmurroMetadata = documentsdomain.Metadata{
	Titles:       []string{"Dom Casmurro"},
	Contributors: []documentsdomain.Contributor{{Name: "Machado de Assis", Roles: role("aut"), Creator: true}},
	Languages:    []string{"pt"},
	Publisher:    "Garnier",
	Date:         "1899",
	Identifiers:  []documentsdomain.Identifier{{Scheme: "isbn", Value: "9780000000002"}},
}

const domCasmurroPath = "Machado de Assis/Dom Casmurro/Dom Casmurro (pt, Garnier, 1899).epub"

func settings(layout documentsdomain.LibraryLayout) documentsdomain.LibrarySettings {
	return documentsdomain.LibrarySettings{Layout: layout, Template: documentsdomain.DefaultPathTemplate()}
}

func arrange(t *testing.T, manager *uow.Manager, storage documentsdomain.StorageService, layout documentsdomain.LibraryLayout, fileId uuid.UUID) error {
	t.Helper()
	return manager.Write(context.Background(), func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		return Arrange(ctx, client, storage, settings(layout), fileId)
	})
}

func TestArrangeMovesACatalogedFileIntoTheLibrary(t *testing.T) {
	manager, client := openManager(t)
	upload := "uncataloged/a.epub"
	f := storeDocument(t, client, upload, catalogEdition(t, client, domCasmurroMetadata))
	storage := newMemoryStorage(upload)

	if err := arrange(t, manager, storage, documentsdomain.LibraryOrganized, f.ID); err != nil {
		t.Fatalf("Arrange: %v", err)
	}

	if got := client.File.GetX(context.Background(), f.ID).Path; got != domCasmurroPath {
		t.Errorf("File.path = %q, want %q", got, domCasmurroPath)
	}
	if got := storage.paths(); !slices.Equal(got, []string{domCasmurroPath}) {
		t.Errorf("stored = %q, want only the new path", got)
	}
	if storage.files[domCasmurroPath] != upload {
		t.Error("the new path does not hold the uploaded bytes")
	}
}

func TestArrangeLeavesAPlacedFileAlone(t *testing.T) {
	manager, client := openManager(t)
	placed := strings.TrimSuffix(domCasmurroPath, ".epub") + " (3).epub"
	f := storeDocument(t, client, placed, catalogEdition(t, client, domCasmurroMetadata))
	storage := newMemoryStorage(placed)

	if err := arrange(t, manager, storage, documentsdomain.LibraryOrganized, f.ID); err != nil {
		t.Fatalf("Arrange: %v", err)
	}
	if got := storage.paths(); !slices.Equal(got, []string{placed}) {
		t.Errorf("stored = %q, want the file left at %q", got, placed)
	}
}

func TestArrangeSkipsTakenPaths(t *testing.T) {
	manager, client := openManager(t)
	m := catalogEdition(t, client, domCasmurroMetadata)
	storeDocument(t, client, domCasmurroPath, m)
	second := strings.TrimSuffix(domCasmurroPath, ".epub") + " (2).epub"
	f := storeDocument(t, client, "uncataloged/b.epub", m)
	storage := newMemoryStorage(domCasmurroPath, second, "uncataloged/b.epub")

	if err := arrange(t, manager, storage, documentsdomain.LibraryOrganized, f.ID); err != nil {
		t.Fatalf("Arrange: %v", err)
	}
	third := strings.TrimSuffix(domCasmurroPath, ".epub") + " (3).epub"
	if got := client.File.GetX(context.Background(), f.ID).Path; got != third {
		t.Errorf("File.path = %q, want %q, past the File's path and the stray file", got, third)
	}
	if storage.files[second] != second {
		t.Error("the stray file was overwritten")
	}
}

func TestArrangeFollowsTheLayout(t *testing.T) {
	tests := []struct {
		layout   documentsdomain.LibraryLayout
		from     string
		wantPath string
	}{
		{documentsdomain.LibraryFlat, "uncataloged/a.epub", "uncataloged/a.epub"},
		{documentsdomain.LibraryFixed, "uncataloged/a.epub", domCasmurroPath},
		{documentsdomain.LibraryFixed, "Machado/Old/a.epub", "Machado/Old/a.epub"},
		{documentsdomain.LibraryOrganized, "Machado/Old/a.epub", domCasmurroPath},
	}
	for _, tt := range tests {
		t.Run(string(tt.layout)+" "+tt.from, func(t *testing.T) {
			manager, client := openManager(t)
			f := storeDocument(t, client, tt.from, catalogEdition(t, client, domCasmurroMetadata))
			storage := newMemoryStorage(tt.from)

			if err := arrange(t, manager, storage, tt.layout, f.ID); err != nil {
				t.Fatalf("Arrange: %v", err)
			}
			if got := client.File.GetX(context.Background(), f.ID).Path; got != tt.wantPath {
				t.Errorf("File.path = %q, want %q", got, tt.wantPath)
			}
			if got := storage.paths(); !slices.Equal(got, []string{tt.wantPath}) {
				t.Errorf("stored = %q, want %q", got, tt.wantPath)
			}
		})
	}
}

func TestArrangeLeavesAnUncatalogedFileWaiting(t *testing.T) {
	manager, client := openManager(t)
	f := storeDocument(t, client, "uncataloged/a.pdf", nil)
	storage := newMemoryStorage("uncataloged/a.pdf")

	if err := arrange(t, manager, storage, documentsdomain.LibraryOrganized, f.ID); err != nil {
		t.Fatalf("Arrange: %v", err)
	}
	if got := storage.paths(); !slices.Equal(got, []string{"uncataloged/a.pdf"}) {
		t.Errorf("stored = %q", got)
	}
}

func TestASharedFileFollowsItsOldestCatalogedDocument(t *testing.T) {
	manager, client := openManager(t)
	ctx := context.Background()
	f := storeDocument(t, client, "uncataloged/a.epub", nil)
	client.Document.Create().SetFile(f).SetManifestation(catalogEdition(t, client, domCasmurroMetadata)).SaveX(ctx)
	helena := domCasmurroMetadata
	helena.Titles = []string{"Helena"}
	helena.Identifiers = []documentsdomain.Identifier{{Scheme: "isbn", Value: "9780000000019"}}
	client.Document.Create().SetFile(f).SetManifestation(catalogEdition(t, client, helena)).SaveX(ctx)
	storage := newMemoryStorage("uncataloged/a.epub")

	if err := arrange(t, manager, storage, documentsdomain.LibraryOrganized, f.ID); err != nil {
		t.Fatalf("Arrange: %v", err)
	}
	if got := client.File.GetX(ctx, f.ID).Path; got != domCasmurroPath {
		t.Errorf("File.path = %q, want %q", got, domCasmurroPath)
	}
}

func TestAMoveThatDoesNotCommitLeavesTheFileWhereItWas(t *testing.T) {
	manager, client := openManager(t)
	upload := "uncataloged/a.epub"
	f := storeDocument(t, client, upload, catalogEdition(t, client, domCasmurroMetadata))
	storage := newMemoryStorage(upload)
	failure := errors.New("failure")

	err := manager.Write(context.Background(), func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		if err := Arrange(ctx, client, storage, settings(documentsdomain.LibraryOrganized), f.ID); err != nil {
			return err
		}
		return failure
	})

	if !errors.Is(err, failure) {
		t.Fatalf("Write = %v, want %v", err, failure)
	}
	if got := client.File.GetX(context.Background(), f.ID).Path; got != upload {
		t.Errorf("File.path = %q, want %q", got, upload)
	}
	if got := storage.paths(); !slices.Equal(got, []string{upload}) {
		t.Errorf("stored = %q, want only %q", got, upload)
	}
}

func TestAFailedLinkFailsTheArrangement(t *testing.T) {
	manager, client := openManager(t)
	f := storeDocument(t, client, "uncataloged/a.epub", catalogEdition(t, client, domCasmurroMetadata))
	storage := newMemoryStorage("uncataloged/a.epub")
	storage.fail = fs.ErrPermission

	if err := arrange(t, manager, storage, documentsdomain.LibraryOrganized, f.ID); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Arrange = %v, want %v", err, fs.ErrPermission)
	}
}

func TestArrangeFilesOfWorksMovesEveryEditionOfTheWork(t *testing.T) {
	manager, client := openManager(t)
	ctx := context.Background()
	anonymous := domCasmurroMetadata
	anonymous.Contributors = nil
	anonymous.Publisher = ""
	anonymous.Date = ""
	first := catalogEdition(t, client, anonymous)
	second := client.Manifestation.Create().SetTitle("Dom Casmurro").AddExpressions(first.QueryExpressions().OnlyX(ctx)).SaveX(ctx)
	firstFile := storeDocument(t, client, "Various/Dom Casmurro/Dom Casmurro (pt).epub", first)
	secondFile := storeDocument(t, client, "Various/Dom Casmurro/Dom Casmurro (pt) (2).epub", second)
	other := storeDocument(t, client, "uncataloged/other.pdf", nil)
	storage := newMemoryStorage(firstFile.Path, secondFile.Path, other.Path)
	machado := client.Agent.Create().SetName("Machado de Assis").SaveX(ctx)
	client.WorkContribution.Create().
		SetWork(first.QueryExpressions().QueryWork().OnlyX(ctx)).
		SetAgent(machado).
		SetRole(catalog.WorkRoleAuthor).
		SetPosition(1).
		SaveX(ctx)

	err := manager.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		return ArrangeFilesOfWorks(ctx, client, storage, settings(documentsdomain.LibraryOrganized), first.ID)
	})

	if err != nil {
		t.Fatalf("ArrangeFilesOfWorks: %v", err)
	}
	want := []string{
		"Machado de Assis/Dom Casmurro/Dom Casmurro (pt) (2).epub",
		"Machado de Assis/Dom Casmurro/Dom Casmurro (pt).epub",
		"uncataloged/other.pdf",
	}
	if got := storage.paths(); !slices.Equal(got, want) {
		t.Errorf("stored = %q, want %q", got, want)
	}
}

func TestPathValuesOfATranslatedEdition(t *testing.T) {
	_, client := openManager(t)
	m := catalogEdition(t, client, documentsdomain.Metadata{
		Titles: []string{"Good Omens"},
		Contributors: []documentsdomain.Contributor{
			{Name: "Neil Gaiman", Roles: role("aut"), Creator: true},
			{Name: "Terry Pratchett", Roles: role("aut"), Creator: true},
			{Name: "Ada Lovelace", Roles: role("trl")},
		},
		Languages:   []string{"pt"},
		Identifiers: []documentsdomain.Identifier{{Scheme: "isbn", Value: "9780000000002"}},
	})
	query := client.Manifestation.Query().Where(manifestation.IDEQ(m.ID))
	withPathValues(query)
	loaded := query.OnlyX(context.Background())

	got := pathValuesOf(loaded)
	want := documentsdomain.PathValues{
		Author:     "Neil Gaiman",
		Authors:    "Neil Gaiman & Terry Pratchett",
		Work:       "Good Omens",
		Title:      "Good Omens",
		Language:   "pt",
		ISBN:       "9780000000002",
		Translator: "Ada Lovelace",
	}
	if got != want {
		t.Errorf("pathValuesOf = %+v, want %+v", got, want)
	}
}

func TestATemplateWithoutDirectoriesPlacesFilesAtTheRoot(t *testing.T) {
	template, err := documentsdomain.ParsePathTemplate("{title} - {authors}")
	if err != nil {
		t.Fatal(err)
	}
	place := libraryPlaceOf(template, documentsdomain.PathValues{Title: "Good Omens", Authors: "Neil Gaiman & Terry Pratchett"}, ".epub")
	if got, want := place.path(2), "Good Omens - Neil Gaiman & Terry Pratchett (2).epub"; got != want {
		t.Errorf("path(2) = %q, want %q", got, want)
	}
	if !place.holds("Good Omens - Neil Gaiman & Terry Pratchett.epub") {
		t.Error("the place does not hold its own path")
	}
}

func TestAFileMissingFromStorageStaysWhereItIs(t *testing.T) {
	manager, client := openManager(t)
	f := storeDocument(t, client, "uncataloged/a.epub", catalogEdition(t, client, domCasmurroMetadata))

	if err := arrange(t, manager, newMemoryStorage(), documentsdomain.LibraryOrganized, f.ID); err != nil {
		t.Fatalf("Arrange: %v", err)
	}
	if got := client.File.GetX(context.Background(), f.ID).Path; got != "uncataloged/a.epub" {
		t.Errorf("File.path = %q, want it unchanged", got)
	}
}
