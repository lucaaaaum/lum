package workers

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"lum/ent"
	"lum/ent/agent"
	"lum/ent/agentprofile"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/catalog"
)

type fakeAgentSource struct {
	profile *catalog.AgentProfile
	err     error
	queries []catalog.AgentQuery
}

func (s *fakeAgentSource) Profile(_ context.Context, query catalog.AgentQuery) (*catalog.AgentProfile, error) {
	s.queries = append(s.queries, query)
	return s.profile, s.err
}

func profileWorker(t *testing.T, source *fakeAgentSource, names []catalog.AgentSourceName) (*AgentProfileLookupWorker, *ent.Client) {
	t.Helper()
	manager, client := openManager(t)
	configured := system.Configured{Settings: system.Settings{AgentSources: names}}
	sources := map[catalog.AgentSourceName]catalog.AgentSource{catalog.AgentSourceWikimedia: source}
	return NewAgentProfileLookupWorker(manager, sources, configured, []string{"en", "pt"}), client
}

func profileJob(agentId uuid.UUID) *river.Job[AgentProfileLookupArgs] {
	return &river.Job[AgentProfileLookupArgs]{JobRow: &rivertype.JobRow{}, Args: AgentProfileLookupArgs{AgentId: agentId}}
}

var wikimediaOnly = []catalog.AgentSourceName{catalog.AgentSourceWikimedia}

func TestProfileLookupSavesWhatTheSourceFound(t *testing.T) {
	source := &fakeAgentSource{profile: &catalog.AgentProfile{
		Identifier: "Q311145",
		Texts:      []catalog.ProfileText{{Kind: catalog.ProfileTextQuote, Language: "pt", Text: "Não tive filhos."}},
	}}
	worker, client := profileWorker(t, source, wikimediaOnly)
	machado := client.Agent.Create().SetName("Machado de Assis").SetSortName("Assis, Machado de").SetBeginDate("1839-06-21").SetEndDate("1908").SaveX(t.Context())

	if err := worker.Work(t.Context(), profileJob(machado.ID)); err != nil {
		t.Fatalf("Work: %v", err)
	}

	if len(source.queries) != 1 {
		t.Fatalf("queries = %d, want 1", len(source.queries))
	}
	query := source.queries[0]
	if query.Name != "Machado de Assis" || query.SortName != "Assis, Machado de" || *query.BeginYear != 1839 || *query.EndYear != 1908 || len(query.Languages) != 2 {
		t.Errorf("query = %+v, want the names, the years and the languages", query)
	}
	saved := client.AgentProfile.Query().Where(agentprofile.AgentID(machado.ID)).WithTexts().OnlyX(t.Context())
	if saved.Source == nil || *saved.Source != catalog.AgentSourceWikimedia || saved.Identifier != "Q311145" || len(saved.Edges.Texts) != 1 {
		t.Errorf("profile = %+v, want the source's", saved)
	}
}

func TestProfileLookupRecordsAnAgentNoSourceKnows(t *testing.T) {
	tests := []struct {
		name   string
		kind   agent.Kind
		source *fakeAgentSource
		asked  int
	}{
		{"unknown person", agent.KindPerson, &fakeAgentSource{err: catalog.ErrAgentNotFound}, 1},
		{"organization", agent.KindOrganization, &fakeAgentSource{}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			worker, client := profileWorker(t, test.source, wikimediaOnly)
			unknown := client.Agent.Create().SetName("Ninguém").SetKind(test.kind).SaveX(t.Context())

			if err := worker.Work(t.Context(), profileJob(unknown.ID)); err != nil {
				t.Fatalf("Work: %v", err)
			}
			saved := client.AgentProfile.Query().Where(agentprofile.AgentID(unknown.ID)).OnlyX(t.Context())
			if saved.Source != nil || len(test.source.queries) != test.asked {
				t.Errorf("profile = %+v after %d queries, want none found after %d", saved, len(test.source.queries), test.asked)
			}
		})
	}
}

func TestProfileLookupWithEverySourceOff(t *testing.T) {
	source := &fakeAgentSource{}
	worker, client := profileWorker(t, source, []catalog.AgentSourceName{})
	machado := client.Agent.Create().SetName("Machado de Assis").SaveX(t.Context())

	var cancel *river.JobCancelError
	if err := worker.Work(t.Context(), profileJob(machado.ID)); !errors.As(err, &cancel) {
		t.Errorf("Work = %v, want the job cancelled", err)
	}
	if client.AgentProfile.Query().ExistX(t.Context()) || len(source.queries) != 0 {
		t.Error("a lookup with every source off saved a profile or asked a source")
	}
}

func TestProfileLookupRetriesWhenTheSourceFails(t *testing.T) {
	failure := errors.New("rate limited")
	worker, client := profileWorker(t, &fakeAgentSource{err: failure}, wikimediaOnly)
	machado := client.Agent.Create().SetName("Machado de Assis").SaveX(t.Context())

	if err := worker.Work(t.Context(), profileJob(machado.ID)); !errors.Is(err, failure) {
		t.Errorf("Work = %v, want the failure for River to retry", err)
	}
	if client.AgentProfile.Query().ExistX(t.Context()) {
		t.Error("a failed lookup saved a profile")
	}
}

func TestProfileLookupOfADeletedAgent(t *testing.T) {
	worker, _ := profileWorker(t, &fakeAgentSource{}, wikimediaOnly)
	if err := worker.Work(t.Context(), profileJob(uuid.Must(uuid.NewV7()))); err != nil {
		t.Errorf("Work = %v, want nothing to do", err)
	}
}

func TestTheProfileLookupIsScheduledOnceWithItsUnitOfWork(t *testing.T) {
	db, inserter := openJobQueue(t)
	enqueue := EnqueueAgentProfileLookup(inserter)
	manager := uow.NewManager(db)

	agentId := uuid.New()
	for range 2 {
		if err := manager.Write(t.Context(), func(ctx context.Context) error { return enqueue(ctx, agentId) }); err != nil {
			t.Fatalf("enqueue: %v", err)
		}
	}
	if got := countJobs(t, db, AgentProfileLookupArgs{}.Kind(), QueueMetadata); got != 1 {
		t.Errorf("jobs = %d, want one however often the profile was asked for", got)
	}
	if err := enqueue(t.Context(), uuid.New()); err == nil {
		t.Error("enqueue outside a unit of work succeeded, want an error")
	}
}
