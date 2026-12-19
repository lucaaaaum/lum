package documents

import (
	"context"
	"testing"

	"lum/ent"
	"lum/ent/workcontribution"
	"lum/internal/domain/catalog"
	documentsdomain "lum/internal/domain/documents"

	"github.com/google/uuid"
)

func TestLookupQuerySendsTheISBN(t *testing.T) {
	client := openClient(t)
	m := catalogOrFail(t, client, domCasmurro("9780000000002"))

	query, err := LookupQuery(context.Background(), client, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if query != (documentsdomain.MetadataQuery{ISBN: "9780000000002"}) {
		t.Errorf("query = %+v, want only the ISBN", query)
	}
}

func TestLookupQuerySendsTitleAndAuthorWithoutISBN(t *testing.T) {
	client := openClient(t)
	m := catalogOrFail(t, client, domCasmurro(""))

	query, err := LookupQuery(context.Background(), client, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if query != (documentsdomain.MetadataQuery{Title: "Dom Casmurro", Author: "Machado de Assis"}) {
		t.Errorf("query = %+v, want the title and the author", query)
	}
}

func TestEnrichFillsOnlyWhatIsMissing(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	file := domCasmurro("9780000000002")
	file.Publisher = ""
	file.Languages = nil
	m := catalogOrFail(t, client, file)

	found := documentsdomain.Metadata{
		Titles:      []string{"Another title"},
		Subtitle:    "Romance",
		Date:        "2019-03-01",
		Description: "This edition.",
		Publisher:   "Garnier",
		Languages:   []string{"por"},
		Identifiers: []documentsdomain.Identifier{
			{Scheme: "isbn", Value: "9780000000002"},
			{Scheme: "open_library", Value: "OL1M"},
		},
		Contributors:    []documentsdomain.Contributor{{Name: "Someone Else", Roles: role("aut"), Creator: true}},
		OriginDate:      "1899",
		WorkDescription: "A story about Capitu.",
	}
	for range 2 {
		if err := Enrich(ctx, client, m.ID, found); err != nil {
			t.Fatalf("Enrich: %v", err)
		}
	}

	m = client.Manifestation.GetX(ctx, m.ID)
	if m.Title != "Dom Casmurro" {
		t.Errorf("title = %q, want the file's", m.Title)
	}
	if m.PublicationDate != "1899" {
		t.Errorf("publication date = %q, want the file's", m.PublicationDate)
	}
	if m.Subtitle != "Romance" || m.Description != "This edition." {
		t.Errorf("subtitle and description = %q / %q, want the source's", m.Subtitle, m.Description)
	}
	if n := count(t, m.QueryIdentifiers()); n != 2 {
		t.Errorf("identifiers = %d, want the ISBN and the Open Library id", n)
	}
	publisher := m.QueryContributions().WithAgent().OnlyX(ctx)
	if publisher.Role != catalog.ManifestationRolePublisher || publisher.Edges.Agent.Name != "Garnier" {
		t.Errorf("publisher = %+v", publisher)
	}
	if e := expressionOf(t, m); e.Language != "pt" {
		t.Errorf("language = %q, want the source's, canonicalized", e.Language)
	}
	w := workOf(t, m)
	if w.OriginDate != "1899" || w.Description != "A story about Capitu." {
		t.Errorf("work = %q / %q", w.OriginDate, w.Description)
	}
	authors := w.QueryContributions().Where(workcontribution.RoleEQ(catalog.WorkRoleAuthor)).QueryAgent().AllX(ctx)
	if len(authors) != 1 || authors[0].Name != "Machado de Assis" {
		t.Errorf("authors = %v, want only the file's", authors)
	}
}

func TestEnrichAddsAuthorsToAWorkWithout(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	file := domCasmurro("9780000000002")
	file.Contributors = nil
	m := catalogOrFail(t, client, file)

	found := documentsdomain.Metadata{Contributors: []documentsdomain.Contributor{
		{Name: "Machado de Assis", Roles: role("aut"), Creator: true},
		{Name: "MACHADO DE ASSIS", Roles: role("aut"), Creator: true},
	}}
	if err := Enrich(ctx, client, m.ID, found); err != nil {
		t.Fatalf("Enrich: %v", err)
	}

	authors := workOf(t, m).QueryContributions().WithAgent().AllX(ctx)
	if len(authors) != 1 || authors[0].Edges.Agent.Name != "Machado de Assis" || authors[0].Position != 1 {
		t.Errorf("authors = %+v, want Machado de Assis once", authors)
	}
}

func TestEnrichLeavesTheTextsOfAnOmnibusEditionAlone(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	file := domCasmurro("9780000000002")
	file.Date = ""
	file.Languages = nil
	omnibus := catalogOrFail(t, client, file)
	quincasBorba := catalogOrFail(t, client, book("Quincas Borba", "Machado de Assis"))
	second := quincasBorba.QueryExpressions().OnlyX(ctx)
	client.Manifestation.UpdateOne(omnibus).AddExpressions(second).ExecX(ctx)

	err := Enrich(ctx, client, omnibus.ID, documentsdomain.Metadata{
		Date:       "1899",
		Languages:  []string{"pt"},
		OriginDate: "1899",
	})
	if err != nil {
		t.Fatalf("Enrich: %v", err)
	}
	if got := client.Manifestation.GetX(ctx, omnibus.ID); got.PublicationDate != "1899" {
		t.Errorf("publication date = %q, want the source's 1899", got.PublicationDate)
	}
	for _, e := range client.Manifestation.GetX(ctx, omnibus.ID).QueryExpressions().WithWork().AllX(ctx) {
		if e.Edges.Work.OriginDate != "" {
			t.Errorf("origin date of %q = %q, want it left alone", e.Edges.Work.Title, e.Edges.Work.OriginDate)
		}
		if e.Edges.Work.Title == "Dom Casmurro" && e.Language != "und" {
			t.Errorf("language of Dom Casmurro's text = %q, want und left alone", e.Language)
		}
	}
}

func TestEnrichFillsAnUndeterminedLanguage(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	file := domCasmurro("9780000000002")
	file.Languages = nil
	m := catalogOrFail(t, client, file)

	if err := Enrich(ctx, client, m.ID, documentsdomain.Metadata{Languages: []string{"por"}}); err != nil {
		t.Fatalf("Enrich: %v", err)
	}
	if got := m.QueryExpressions().OnlyX(ctx).Language; got != "pt" {
		t.Errorf("language = %q, want the source's, canonicalized to pt", got)
	}
}

func TestEnrichReportsAMissingManifestation(t *testing.T) {
	if err := Enrich(context.Background(), openClient(t), uuid.New(), documentsdomain.Metadata{}); !ent.IsNotFound(err) {
		t.Errorf("Enrich = %v, want not found", err)
	}
}
