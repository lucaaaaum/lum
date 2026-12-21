package documents

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/agent"
	"lum/ent/agentrelation"
	"lum/ent/work"
	"lum/internal/domain/catalog"
	documentsdomain "lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

var everything = Page{Limit: 100}

func newUser(t *testing.T, client *ent.Client, username string) *ent.User {
	t.Helper()
	u, err := client.User.Create().SetUsername(username).Save(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// shelve catalogs meta and gives owner a Document of it.
func shelve(t *testing.T, client *ent.Client, owner *ent.User, visibility sharing.Visibility, meta documentsdomain.Metadata) *ent.Manifestation {
	t.Helper()
	ctx := context.Background()
	m := catalogOrFail(t, client, meta)
	file, err := client.File.Create().
		SetMediaType("application/epub+zip").
		SetSize(1).
		SetSha256(strings.ReplaceAll(uuid.NewString()+uuid.NewString(), "-", "")).
		SetPath("uncataloged/" + uuid.NewString() + ".epub").
		Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Document.Create().
		SetFile(file).
		SetOwner(owner).
		SetVisibility(visibility).
		SetManifestation(m).
		Save(ctx); err != nil {
		t.Fatal(err)
	}
	return m
}

func book(title, author string) documentsdomain.Metadata {
	return documentsdomain.Metadata{
		Titles:       []string{title},
		Contributors: []documentsdomain.Contributor{{Name: author, Roles: role("aut"), Creator: true}},
		Languages:    []string{"pt"},
	}
}

func titles[T any](items []T, title func(T) string) string {
	var names []string
	for _, item := range items {
		names = append(names, title(item))
	}
	return strings.Join(names, "|")
}

func workTitle(w *ent.Work) string { return w.Title }

func agentName(a *ent.Agent) string { return a.Name }

func TestTheCatalogIsSeenThroughVisibleDocuments(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	capitu := newUser(t, client, "capitu")
	bentinho := newUser(t, client, "bentinho")
	m := shelve(t, client, capitu, sharing.Private, domCasmurro("9780000000002"))

	for _, tt := range []struct {
		viewer *ent.User
		want   int
	}{{capitu, 1}, {bentinho, 0}} {
		manifestations, total, err := ListManifestations(ctx, client, tt.viewer.ID, ManifestationFilter{}, everything)
		if err != nil || total != tt.want || len(manifestations) != tt.want {
			t.Errorf("%s lists %d manifestations (total %d, err %v), want %d", tt.viewer.Username, len(manifestations), total, err, tt.want)
		}
		works, total, _ := ListWorks(ctx, client, tt.viewer.ID, WorkFilter{}, everything)
		if total != tt.want || len(works) != tt.want {
			t.Errorf("%s lists %d works, want %d", tt.viewer.Username, total, tt.want)
		}
		expressions, total, _ := ListExpressions(ctx, client, tt.viewer.ID, ExpressionFilter{}, everything)
		if total != tt.want || len(expressions) != tt.want {
			t.Errorf("%s lists %d expressions, want %d", tt.viewer.Username, total, tt.want)
		}
		// Machado de Assis, and Garnier as the publisher.
		agents, total, _ := ListAgents(ctx, client, tt.viewer.ID, AgentFilter{}, everything)
		if total != 2*tt.want || len(agents) != 2*tt.want {
			t.Errorf("%s lists %d agents, want %d", tt.viewer.Username, total, 2*tt.want)
		}
	}
	if _, err := GetManifestation(ctx, client, bentinho.ID, m.ID); !ent.IsNotFound(err) {
		t.Errorf("GetManifestation of a private edition = %v, want not found", err)
	}

	if err := client.Document.Update().SetVisibility(sharing.Public).Exec(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := GetManifestation(ctx, client, bentinho.ID, m.ID); err != nil {
		t.Errorf("GetManifestation of a public edition: %v", err)
	}
}

func TestADocumentWithoutOwnerRevealsNothing(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	capitu := newUser(t, client, "capitu")
	shelve(t, client, capitu, sharing.Public, domCasmurro(""))
	if err := client.Document.Update().ClearOwner().Exec(ctx); err != nil {
		t.Fatal(err)
	}

	if _, total, _ := ListWorks(ctx, client, capitu.ID, WorkFilter{}, everything); total != 0 {
		t.Errorf("lists %d works through an ownerless document, want 0", total)
	}
}

func TestManifestationDetailsCarryTheCatalog(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	capitu := newUser(t, client, "capitu")
	m := shelve(t, client, capitu, sharing.Private, domCasmurro("9780000000002"))

	found, err := GetManifestation(ctx, client, capitu.ID, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	dto := ManifestationFromEntity(found)
	if len(dto.Identifiers) != 1 || dto.Identifiers[0].Value != "9780000000002" {
		t.Errorf("identifiers = %+v", dto.Identifiers)
	}
	if len(dto.Contributions) != 1 || dto.Contributions[0].Role != catalog.ManifestationRolePublisher || dto.Contributions[0].Agent.Name != "Garnier" {
		t.Errorf("contributions = %+v, want Garnier as publisher", dto.Contributions)
	}
	if len(dto.Expressions) != 1 || dto.Expressions[0].Language != "pt" || dto.Expressions[0].Work.Title != "Dom Casmurro" {
		t.Fatalf("expressions = %+v", dto.Expressions)
	}
	if authors := dto.Expressions[0].Work.Authors; len(authors) != 1 || authors[0].Name != "Machado de Assis" {
		t.Errorf("authors = %+v", authors)
	}
}

func TestADocumentSummarizesItsManifestation(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	capitu := newUser(t, client, "capitu")
	shelve(t, client, capitu, sharing.Private, domCasmurro("9780000000002"))

	doc, err := WithManifestationSummary(client.Document.Query()).WithFile().Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	summary := FromEntity(doc, false, false).Manifestation
	if summary == nil || summary.Title != "Dom Casmurro" || summary.PublicationDate != "1899" || len(summary.Authors) != 1 || summary.Authors[0].Name != "Machado de Assis" {
		t.Errorf("summary = %+v", summary)
	}
}

func TestListingsSortByTitleIgnoringCaseAccentsAndArticles(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	capitu := newUser(t, client, "capitu")
	for _, title := range []string{"Zé", "Dom Casmurro", "Água viva", "O Alienista", "édipo"} {
		shelve(t, client, capitu, sharing.Private, book(title, "Machado de Assis"))
	}
	alienista := client.Work.Query().Where(work.Title("O Alienista")).OnlyX(ctx)
	if err := alienista.Update().SetSortTitle("Alienista, O").Exec(ctx); err != nil {
		t.Fatal(err)
	}

	works, _, err := ListWorks(ctx, client, capitu.ID, WorkFilter{}, everything)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := titles(works, workTitle), "Água viva|O Alienista|Dom Casmurro|édipo|Zé"; got != want {
		t.Errorf("order = %s, want %s", got, want)
	}

	if err := alienista.Update().ClearSortTitle().Exec(ctx); err != nil {
		t.Fatal(err)
	}
	if key := client.Work.GetX(ctx, alienista.ID).SortKey; key != "o alienista" {
		t.Errorf("sort key without a sort title = %q, want the title's", key)
	}
}

func TestBulkUpdatesKeepSortKeysInSync(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	capitu := newUser(t, client, "capitu")
	shelve(t, client, capitu, sharing.Private, book("Dom Casmurro", "Machado de Assis"))

	if err := client.Work.Update().SetSortTitle("Casmurro, Dom").Exec(ctx); err == nil {
		t.Error("a bulk update of the sort title alone succeeded, leaving the sort key stale")
	}
	if err := client.Work.Update().SetSortTitle("Casmurro, Dom").SetTitle("Dom Casmurro").Exec(ctx); err != nil {
		t.Errorf("a bulk update of both fields: %v", err)
	}
}

func TestSearchIgnoresCaseAccentsAndPunctuation(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	capitu := newUser(t, client, "capitu")
	shelve(t, client, capitu, sharing.Private, domCasmurro("9780000000002"))
	shelve(t, client, capitu, sharing.Private, book("Édipo Rei", "Sófocles"))
	tests := []struct {
		name string
		list func(q string) string
		q    string
		want string
	}{
		{"work by accentless title", worksMatching(ctx, client, capitu.ID), "EDIPO", "Édipo Rei"},
		{"work by a part of the title", worksMatching(ctx, client, capitu.ID), "casm", "Dom Casmurro"},
		{"agent by sort name", agentsMatching(ctx, client, capitu.ID), "assis, machado", "Machado de Assis"},
		{"agent by accentless name", agentsMatching(ctx, client, capitu.ID), "sofocles", "Sófocles"},
		{"manifestation by hyphenated ISBN", manifestationsMatching(ctx, client, capitu.ID), "978-0-00-000000-2", "Dom Casmurro"},
		{"punctuation alone filters nothing", worksMatching(ctx, client, capitu.ID), "?!", "Dom Casmurro|Édipo Rei"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.list(tt.q); got != tt.want {
				t.Errorf("q=%q found %s, want %s", tt.q, got, tt.want)
			}
		})
	}
}

func worksMatching(ctx context.Context, client *ent.Client, viewerId uuid.UUID) func(string) string {
	return func(q string) string {
		works, _, _ := ListWorks(ctx, client, viewerId, WorkFilter{Query: q}, everything)
		return titles(works, workTitle)
	}
}

func agentsMatching(ctx context.Context, client *ent.Client, viewerId uuid.UUID) func(string) string {
	return func(q string) string {
		agents, _, _ := ListAgents(ctx, client, viewerId, AgentFilter{Query: q}, everything)
		return titles(agents, agentName)
	}
}

func manifestationsMatching(ctx context.Context, client *ent.Client, viewerId uuid.UUID) func(string) string {
	return func(q string) string {
		manifestations, _, _ := ListManifestations(ctx, client, viewerId, ManifestationFilter{Query: q}, everything)
		return titles(manifestations, func(m *ent.Manifestation) string { return m.Title })
	}
}

func TestATranslatedTitleFindsItsWork(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	capitu := newUser(t, client, "capitu")
	shelve(t, client, capitu, sharing.Private, domCasmurro(""))
	translation := domCasmurro("")
	translation.Languages = []string{"en"}
	translation.Contributors = append(translation.Contributors, documentsdomain.Contributor{Name: "Ada Lovelace", Roles: role("trl")})
	m := shelve(t, client, capitu, sharing.Private, translation)
	if err := expressionOf(t, m).Update().SetTitle("Lord Taciturn").Exec(ctx); err != nil {
		t.Fatal(err)
	}

	if got := worksMatching(ctx, client, capitu.ID)("taciturn"); got != "Dom Casmurro" {
		t.Errorf("found %s, want the work of the translation", got)
	}
	expressions, _, _ := ListExpressions(ctx, client, capitu.ID, ExpressionFilter{Language: "en"}, everything)
	if len(expressions) != 1 || expressions[0].Title != "Lord Taciturn" {
		t.Errorf("English expressions = %v", expressions)
	}
	translators, _, _ := ListExpressions(ctx, client, capitu.ID, ExpressionFilter{Role: catalog.ExpressionRoleTranslator}, everything)
	if len(translators) != 1 {
		t.Errorf("expressions with a translator = %d, want 1", len(translators))
	}
}

func TestFiltersFollowTheLinksBetweenRecords(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	capitu := newUser(t, client, "capitu")
	first := shelve(t, client, capitu, sharing.Private, domCasmurro("9780000000002"))
	shelve(t, client, capitu, sharing.Private, domCasmurro("9780000000019"))
	shelve(t, client, capitu, sharing.Private, book("Édipo Rei", "Sófocles"))
	domCasmurro := workOf(t, first)
	machado := client.Agent.Query().Where(agent.Name("Machado de Assis")).OnlyX(ctx)

	editions, total, _ := ListManifestations(ctx, client, capitu.ID, ManifestationFilter{WorkId: &domCasmurro.ID}, everything)
	if total != 2 || len(editions) != 2 {
		t.Errorf("editions of Dom Casmurro = %d, want 2", total)
	}
	works, _, _ := ListWorks(ctx, client, capitu.ID, WorkFilter{AgentId: &machado.ID, Role: catalog.WorkRoleAuthor}, everything)
	if got := titles(works, workTitle); got != "Dom Casmurro" {
		t.Errorf("works by Machado = %s", got)
	}
	if works, _, _ := ListWorks(ctx, client, capitu.ID, WorkFilter{AgentId: &machado.ID, Role: catalog.WorkRoleIllustrator}, everything); len(works) != 0 {
		t.Errorf("works Machado illustrated = %d, want 0", len(works))
	}
	expressions, _, err := ListExpressionsOfWork(ctx, client, capitu.ID, domCasmurro.ID, everything)
	if err != nil || len(expressions) != 1 {
		t.Fatalf("expressions of Dom Casmurro = %d, %v", len(expressions), err)
	}

	if _, total, _ := ListManifestations(ctx, client, capitu.ID, ManifestationFilter{ExpressionId: &expressions[0].ID}, everything); total != 2 {
		t.Errorf("editions of the Portuguese text = %d, want 2", total)
	}
	garnier := client.Agent.Query().Where(agent.Name("Garnier")).OnlyX(ctx)
	if _, total, _ := ListManifestations(ctx, client, capitu.ID, ManifestationFilter{AgentId: &garnier.ID, Role: catalog.ManifestationRolePublisher}, everything); total != 2 {
		t.Errorf("editions Garnier published = %d, want 2", total)
	}
	if _, total, _ := ListManifestations(ctx, client, capitu.ID, ManifestationFilter{AgentId: &machado.ID}, everything); total != 0 {
		t.Errorf("editions Machado contributed to = %d, want 0, since he wrote the Work", total)
	}
	if _, total, _ := ListManifestations(ctx, client, capitu.ID, ManifestationFilter{Query: "978-0-00-000000"}, everything); total != 0 {
		t.Errorf("editions matching a partial ISBN = %d, want 0", total)
	}

	if found, _, _ := ListExpressions(ctx, client, capitu.ID, ExpressionFilter{Query: "edipo"}, everything); len(found) != 1 || found[0].Edges.Work.Title != "Édipo Rei" {
		t.Errorf("expressions matching edipo = %d, want the text of Édipo Rei", len(found))
	}
	if _, total, _ := ListExpressions(ctx, client, capitu.ID, ExpressionFilter{WorkId: &domCasmurro.ID}, everything); total != 1 {
		t.Errorf("expressions of Dom Casmurro = %d, want 1", total)
	}
	if _, total, _ := ListExpressions(ctx, client, capitu.ID, ExpressionFilter{AgentId: &machado.ID, Role: catalog.ExpressionRoleTranslator}, everything); total != 0 {
		t.Errorf("expressions Machado translated = %d, want 0", total)
	}
	if found, err := GetExpression(ctx, client, capitu.ID, expressions[0].ID); err != nil || found.Edges.Work.Title != "Dom Casmurro" {
		t.Errorf("GetExpression = %v, %v; want the text of Dom Casmurro", found, err)
	}

	page, total, _ := ListWorks(ctx, client, capitu.ID, WorkFilter{}, Page{Offset: 1, Limit: 1})
	if total != 2 || titles(page, workTitle) != "Édipo Rei" {
		t.Errorf("second page = %s (total %d)", titles(page, workTitle), total)
	}
}

func TestRelatedAgentsAreSeenOneHopAway(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	capitu := newUser(t, client, "capitu")
	shelve(t, client, capitu, sharing.Private, book("Dom Casmurro", "Machado de Assis"))
	machado := client.Agent.Query().Where(agent.Name("Machado de Assis")).OnlyX(ctx)
	carolina := client.Agent.Create().SetName("Carolina Augusta Xavier de Novais").SaveX(ctx)
	brother := client.Agent.Create().SetName("Faustino Xavier de Novais").SaveX(ctx)
	client.AgentRelation.Create().SetSource(machado).SetTarget(carolina).SetType(agentrelation.TypeSpouseOf).SaveX(ctx)
	client.AgentRelation.Create().SetSource(carolina).SetTarget(brother).SetType(agentrelation.TypeSiblingOf).SaveX(ctx)

	agents, _, _ := ListAgents(ctx, client, capitu.ID, AgentFilter{}, everything)
	if got := titles(agents, agentName); got != "Carolina Augusta Xavier de Novais|Machado de Assis" {
		t.Errorf("agents = %s, want Machado and his wife, not her brother", got)
	}

	relations, total, err := ListAgentRelations(ctx, client, capitu.ID, carolina.ID, everything)
	if err != nil || total != 1 {
		t.Fatalf("relations of Carolina = %d, %v; want only the one to Machado", total, err)
	}
	dto := AgentRelationFromEntity(relations[0])
	if dto.Type != "spouse_of" || (dto.Source.Id != machado.ID && dto.Target.Id != machado.ID) {
		t.Errorf("relation = %+v", dto)
	}
	if _, _, err := ListAgentRelations(ctx, client, capitu.ID, brother.ID, everything); !ent.IsNotFound(err) {
		t.Errorf("relations of an unseen agent = %v, want not found", err)
	}
}
