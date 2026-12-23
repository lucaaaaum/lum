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
	"lum/internal/domain/catalog"
)

type AgentProfileLookupArgs struct {
	AgentId uuid.UUID `json:"agent_id"`
}

func (AgentProfileLookupArgs) Kind() string {
	return "agent_profile_lookup"
}

// Profiles share the metadata queue, so lum asks one external source at a
// time whatever it looks up, and an Agent is looked up once however many
// users open it meanwhile.
func (AgentProfileLookupArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:      QueueMetadata,
		UniqueOpts: river.UniqueOpts{ByArgs: true},
	}
}

// EnqueueAgentProfileLookup returns a function that schedules the lookup of
// an Agent's profile in the transaction of the unit of work in ctx.
func EnqueueAgentProfileLookup(inserter *river.Client[*sql.Tx]) func(context.Context, uuid.UUID) error {
	return func(ctx context.Context, agentId uuid.UUID) error {
		transaction, err := uow.Transaction(ctx)
		if err != nil {
			return err
		}
		_, err = inserter.InsertTx(ctx, transaction, AgentProfileLookupArgs{AgentId: agentId}, nil)
		return err
	}
}

// AgentProfileLookupWorker looks an Agent up in the sources the settings in
// force list, in order of preference: each receives the identifiers the ones
// before it found and fills only what they left missing, and lum keeps what
// they found together, or the fact that none knew the agent.
type AgentProfileLookupWorker struct {
	river.WorkerDefaults[AgentProfileLookupArgs]
	uow        *uow.Manager
	sources    map[catalog.AgentSourceName]catalog.AgentSource
	configured system.Configured
	languages  []string
}

// NewAgentProfileLookupWorker takes every source lum knows, and the languages
// whose texts it keeps, those of the interface.
func NewAgentProfileLookupWorker(uow *uow.Manager, sources map[catalog.AgentSourceName]catalog.AgentSource, configured system.Configured, languages []string) *AgentProfileLookupWorker {
	return &AgentProfileLookupWorker{uow: uow, sources: sources, configured: configured, languages: languages}
}

// Work keeps the lookups outside any transaction, since they are slow and can
// hang. A job left over from before every source was turned off is cancelled
// without saving anything, so turning a source on again looks the agent up.
func (w *AgentProfileLookupWorker) Work(ctx context.Context, job *river.Job[AgentProfileLookupArgs]) error {
	var query catalog.AgentQuery
	var person bool
	var names []catalog.AgentSourceName
	err := w.uow.Read(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		settings, err := system.Current(ctx, client, w.configured)
		if err != nil {
			return err
		}
		names = settings.AgentSources
		query, person, err = appdocuments.ProfileQuery(ctx, client, job.Args.AgentId, w.languages)
		return err
	})
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	var profile *catalog.AgentProfile
	if person {
		if profile, err = w.lookup(ctx, names, query); err != nil {
			return err
		}
	}

	err = w.uow.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		return appdocuments.SaveAgentProfile(ctx, client, job.Args.AgentId, profile)
	})
	if ent.IsNotFound(err) {
		return nil
	}
	return err
}

// errSourcesOff cancels a lookup that no source may answer.
var errSourcesOff = errors.New("every source of agents' profiles is turned off")

// lookup asks each source in turn and merges what they know, or returns nil
// when none knew the agent.
func (w *AgentProfileLookupWorker) lookup(ctx context.Context, names []catalog.AgentSourceName, query catalog.AgentQuery) (*catalog.AgentProfile, error) {
	var merged *catalog.AgentProfile
	asked := 0
	for _, name := range names {
		source, ok := w.sources[name]
		if !ok {
			continue
		}
		asked++
		found, err := source.Profile(ctx, query)
		if errors.Is(err, catalog.ErrAgentNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if merged == nil {
			merged = &catalog.AgentProfile{}
		}
		merged.FillMissing(*found)
		query.Identifiers = merged.Identifiers
	}
	if asked == 0 {
		return nil, river.JobCancel(errSourcesOff)
	}
	return merged, nil
}
