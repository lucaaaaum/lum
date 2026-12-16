package documents

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"

	"lum/ent"
	"lum/ent/agent"
	_ "lum/ent/runtime"
	"lum/internal/domain/catalog"
	documentsdomain "lum/internal/domain/documents"
)

func openClient(t *testing.T) *ent.Client {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	t.Cleanup(func() { client.Close() })
	if err := client.Schema.Create(context.Background()); err != nil {
		t.Fatal(err)
	}
	return client
}

func role(codes ...string) []documentsdomain.Role {
	roles := make([]documentsdomain.Role, len(codes))
	for i, code := range codes {
		roles[i] = documentsdomain.Role{Value: code, Scheme: documentsdomain.RelatorScheme}
	}
	return roles
}

func domCasmurro(isbn string) documentsdomain.Metadata {
	meta := documentsdomain.Metadata{
		Titles: []string{"Dom Casmurro"},
		Contributors: []documentsdomain.Contributor{
			{Name: "Machado de Assis", SortName: "Assis, Machado de", Roles: role("aut"), Creator: true},
		},
		Languages: []string{"pt"},
		Publisher: "Garnier",
		Date:      "1899",
	}
	if isbn != "" {
		meta.Identifiers = []documentsdomain.Identifier{{Scheme: "isbn", Value: isbn}}
	}
	return meta
}

func catalogOrFail(t *testing.T, client *ent.Client, meta documentsdomain.Metadata) *ent.Manifestation {
	t.Helper()
	m, err := Catalog(context.Background(), client, meta)
	if err != nil {
		t.Fatalf("Catalog: %v", err)
	}
	if m == nil {
		t.Fatal("Catalog returned no manifestation")
	}
	return m
}

func workOf(t *testing.T, m *ent.Manifestation) *ent.Work {
	t.Helper()
	w, err := m.QueryExpressions().QueryWork().Only(context.Background())
	if err != nil {
		t.Fatalf("work of %q: %v", m.Title, err)
	}
	return w
}

func expressionOf(t *testing.T, m *ent.Manifestation) *ent.Expression {
	t.Helper()
	e, err := m.QueryExpressions().Only(context.Background())
	if err != nil {
		t.Fatalf("expression of %q: %v", m.Title, err)
	}
	return e
}

func count[T interface {
	Count(context.Context) (int, error)
}](t *testing.T, query T) int {
	t.Helper()
	n, err := query.Count(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCatalogCreatesTheWholeRecord(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	meta := domCasmurro("9780000000002")
	meta.Subtitle = "Romance"
	meta.Contributors = append(meta.Contributors,
		documentsdomain.Contributor{Name: "Ada Lovelace", Roles: role("trl")},
		documentsdomain.Contributor{Name: "Charles Babbage", Roles: role("wpr", "dsr")},
	)

	m := catalogOrFail(t, client, meta)

	if m.Title != "Dom Casmurro" || m.Subtitle != "Romance" || m.PublicationDate != "1899" {
		t.Errorf("manifestation = %q / %q / %q", m.Title, m.Subtitle, m.PublicationDate)
	}
	if ids := count(t, m.QueryIdentifiers()); ids != 1 {
		t.Errorf("identifiers = %d, want 1", ids)
	}
	w := workOf(t, m)
	if w.Title != "Dom Casmurro" {
		t.Errorf("work title = %q", w.Title)
	}
	author := w.QueryContributions().WithAgent().OnlyX(ctx)
	if author.Role != catalog.WorkRoleAuthor || author.Edges.Agent.Name != "Machado de Assis" || author.Edges.Agent.SortName != "Assis, Machado de" || author.Position != 1 {
		t.Errorf("work contribution = %+v, agent %+v", author, author.Edges.Agent)
	}
	e := expressionOf(t, m)
	if e.Language != "pt" {
		t.Errorf("expression language = %q", e.Language)
	}
	translator := e.QueryContributions().WithAgent().OnlyX(ctx)
	if translator.Role != catalog.ExpressionRoleTranslator || translator.Edges.Agent.Name != "Ada Lovelace" {
		t.Errorf("expression contribution = %+v", translator)
	}

	contributions := m.QueryContributions().WithAgent().AllX(ctx)
	got := map[string]*ent.ManifestationContribution{}
	for _, c := range contributions {
		got[string(c.Role)+"/"+c.RelatorCode] = c
	}
	if c := got["writer_of_preface/"]; c == nil || c.Edges.Agent.Name != "Charles Babbage" || c.Position != 1 {
		t.Errorf("preface contribution = %+v", c)
	}
	if c := got["contributor/dsr"]; c == nil || c.Edges.Agent.Name != "Charles Babbage" || c.Position != 1 {
		t.Errorf("designer contribution = %+v", c)
	}
	if c := got["publisher/"]; c == nil || c.Edges.Agent.Name != "Garnier" || c.Edges.Agent.Kind != agent.KindOrganization || c.Position != 2 {
		t.Errorf("publisher contribution = %+v", c)
	}
	if len(contributions) != 3 {
		t.Errorf("manifestation contributions = %d, want 3", len(contributions))
	}
}

func TestCatalogReusesTheManifestationWithTheSameIdentifier(t *testing.T) {
	client := openClient(t)
	first := catalogOrFail(t, client, domCasmurro("9780000000002"))

	meta := domCasmurro("9780000000002")
	meta.Titles = []string{"Something else"}
	second := catalogOrFail(t, client, meta)

	if second.ID != first.ID {
		t.Error("the same ISBN created another manifestation")
	}
	if n := count(t, client.Work.Query()); n != 1 {
		t.Errorf("works = %d, want 1", n)
	}
}

func TestCatalogReusesWorkExpressionAndAgentsAcrossEditions(t *testing.T) {
	client := openClient(t)
	first := catalogOrFail(t, client, domCasmurro("9780000000002"))

	meta := domCasmurro("")
	meta.Titles = []string{"DOM CASMURRO"}
	meta.Contributors[0].Name = "Assis, Machado de"
	meta.Contributors[0].SortName = ""
	second := catalogOrFail(t, client, meta)

	if second.ID == first.ID {
		t.Fatal("a different edition reused the manifestation")
	}
	if workOf(t, second).ID != workOf(t, first).ID {
		t.Error("the same title and author did not reuse the work")
	}
	if expressionOf(t, second).ID != expressionOf(t, first).ID {
		t.Error("the same language and no translator did not reuse the expression")
	}
	if n := count(t, client.Agent.Query()); n != 2 {
		t.Errorf("agents = %d, want 2 (the author and the publisher)", n)
	}
}

func TestCatalogMatchesAgentsByVariantName(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	machado := client.Agent.Create().SetName("Machado de Assis").SaveX(ctx)
	client.AgentName.Create().SetAgent(machado).SetName("Joaquim Maria Machado de Assis").SaveX(ctx)

	meta := domCasmurro("9780000000002")
	meta.Contributors[0] = documentsdomain.Contributor{Name: "Joaquim Maria Machado de Assís", Roles: role("aut"), Creator: true}
	m := catalogOrFail(t, client, meta)

	c := workOf(t, m).QueryContributions().OnlyX(ctx)
	if c.AgentID != machado.ID {
		t.Error("the variant name did not match the agent")
	}
	if c.CreditedAs != "Joaquim Maria Machado de Assís" {
		t.Errorf("credited_as = %q, want the name as printed", c.CreditedAs)
	}
}

func TestCatalogNeverMergesSimilarNames(t *testing.T) {
	client := openClient(t)
	catalogOrFail(t, client, domCasmurro("9780000000002"))

	meta := domCasmurro("9780000000019")
	meta.Contributors[0] = documentsdomain.Contributor{Name: "M. de Assis", Roles: role("aut"), Creator: true}
	m := catalogOrFail(t, client, meta)

	if n := count(t, client.Work.Query()); n != 2 {
		t.Errorf("works = %d, want 2: a similar name is another agent, so another work", n)
	}
	if workOf(t, m).Title != "Dom Casmurro" {
		t.Error("unexpected work")
	}
}

func TestCatalogCreatesAWorkPerFileWithoutAuthor(t *testing.T) {
	client := openClient(t)
	anthology := func(isbn string) documentsdomain.Metadata {
		return documentsdomain.Metadata{
			Titles:       []string{"Contos"},
			Contributors: []documentsdomain.Contributor{{Name: "Ada Lovelace", Roles: role("edt"), Creator: true}},
			Identifiers:  []documentsdomain.Identifier{{Scheme: "isbn", Value: isbn}},
		}
	}
	first := catalogOrFail(t, client, anthology("9780000000002"))
	second := catalogOrFail(t, client, anthology("9780000000019"))

	if workOf(t, first).ID == workOf(t, second).ID {
		t.Error("two files without author shared a work")
	}
	c := first.QueryContributions().OnlyX(context.Background())
	if c.Role != catalog.ManifestationRoleEditorOfCompilation {
		t.Errorf("editor of an authorless file = %q, want editor_of_compilation", c.Role)
	}
}

func TestCatalogSeparatesExpressionsByLanguageAndTranslator(t *testing.T) {
	client := openClient(t)
	original := catalogOrFail(t, client, domCasmurro("9780000000002"))

	translation := func(isbn, translator string) documentsdomain.Metadata {
		meta := domCasmurro(isbn)
		meta.Languages = []string{"en"}
		meta.Contributors = append(meta.Contributors, documentsdomain.Contributor{Name: translator, Roles: role("trl")})
		return meta
	}
	first := catalogOrFail(t, client, translation("9780000000019", "Ada Lovelace"))
	reprint := catalogOrFail(t, client, translation("9780000000026", "Ada Lovelace"))
	other := catalogOrFail(t, client, translation("9780000000033", "Charles Babbage"))

	if workOf(t, first).ID != workOf(t, original).ID {
		t.Error("a translation under the same title did not reuse the work")
	}
	if expressionOf(t, first).ID == expressionOf(t, original).ID {
		t.Error("a translation shared the original's expression")
	}
	if expressionOf(t, reprint).ID != expressionOf(t, first).ID {
		t.Error("the same translation did not reuse its expression")
	}
	if expressionOf(t, other).ID == expressionOf(t, first).ID {
		t.Error("another translator shared the expression")
	}
}

func TestCatalogCreatesAnExpressionPerFileWithoutLanguage(t *testing.T) {
	client := openClient(t)
	first := domCasmurro("9780000000002")
	first.Languages = nil
	second := domCasmurro("9780000000019")
	second.Languages = nil

	a := catalogOrFail(t, client, first)
	b := catalogOrFail(t, client, second)

	if expressionOf(t, a).ID == expressionOf(t, b).ID {
		t.Error("two files without language shared an expression")
	}
	if expressionOf(t, a).Language != "und" {
		t.Errorf("language = %q, want und", expressionOf(t, a).Language)
	}
}

func TestCatalogLeavesFilesWithoutTitleUncataloged(t *testing.T) {
	client := openClient(t)
	meta := domCasmurro("9780000000002")
	meta.Titles = nil
	m, err := Catalog(context.Background(), client, meta)
	if err != nil || m != nil {
		t.Errorf("Catalog = %v, %v; want nil, nil", m, err)
	}
}

func TestCatalogCutsLongDescriptions(t *testing.T) {
	client := openClient(t)
	meta := domCasmurro("9780000000002")
	meta.Description = strings.Repeat("é", maxDescriptionLength)
	m := catalogOrFail(t, client, meta)
	if len(m.Description) > maxDescriptionLength || !strings.HasPrefix(meta.Description, m.Description) {
		t.Errorf("description is %d bytes, want at most %d and a prefix", len(m.Description), maxDescriptionLength)
	}
}
