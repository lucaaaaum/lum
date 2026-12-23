package documents

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/agent"
	"lum/ent/agentname"
	"lum/ent/agentrelation"
	"lum/ent/expression"
	"lum/ent/expressioncontribution"
	"lum/ent/manifestation"
	"lum/ent/manifestationcontribution"
	"lum/ent/manifestationidentifier"
	"lum/ent/predicate"
	"lum/ent/work"
	"lum/ent/workcontribution"
	"lum/internal/domain/catalog"
	"lum/internal/domain/identifiers"
)

// Catalog records are shared by every user, but a user sees one only through
// a Document they may see, so a private Document never reveals what the
// instance holds. Agents are seen through their credits on what the user sees,
// and through a relation to such an agent (a pseudonym, a relative), one hop
// away.

func ManifestationVisibleTo(viewerId uuid.UUID) predicate.Manifestation {
	return manifestation.HasDocumentsWith(VisibleTo(viewerId))
}

func ExpressionVisibleTo(viewerId uuid.UUID) predicate.Expression {
	return expression.HasManifestationsWith(ManifestationVisibleTo(viewerId))
}

func WorkVisibleTo(viewerId uuid.UUID) predicate.Work {
	return work.HasExpressionsWith(ExpressionVisibleTo(viewerId))
}

func AgentVisibleTo(viewerId uuid.UUID) predicate.Agent {
	credited := creditedFor(viewerId)
	return agent.Or(
		credited,
		agent.HasOutgoingRelationsWith(agentrelation.HasTargetWith(credited)),
		agent.HasIncomingRelationsWith(agentrelation.HasSourceWith(credited)),
	)
}

func creditedFor(viewerId uuid.UUID) predicate.Agent {
	return agent.Or(
		agent.HasWorkContributionsWith(workcontribution.HasWorkWith(WorkVisibleTo(viewerId))),
		agent.HasExpressionContributionsWith(expressioncontribution.HasExpressionWith(ExpressionVisibleTo(viewerId))),
		agent.HasManifestationContributionsWith(manifestationcontribution.HasManifestationWith(ManifestationVisibleTo(viewerId))),
	)
}

// Page is a slice of a listing.
type Page struct {
	Offset int
	Limit  int
}

// ManifestationFilter narrows a listing of Manifestations; zero fields do not
// filter. AgentId and Role match the Manifestation's own contributions.
type ManifestationFilter struct {
	// Query matches a part of the title, ignoring case, accents and
	// punctuation, or an ISBN however it is written.
	Query        string
	WorkId       *uuid.UUID
	ExpressionId *uuid.UUID
	AgentId      *uuid.UUID
	Role         catalog.ManifestationRole
}

func ListManifestations(ctx context.Context, client *ent.Client, viewerId uuid.UUID, filter ManifestationFilter, page Page) ([]*ent.Manifestation, int, error) {
	query := client.Manifestation.Query().Where(ManifestationVisibleTo(viewerId))
	if key := catalog.MatchKey(filter.Query); key != "" {
		query.Where(manifestation.Or(manifestation.TitleKeyContains(key), hasISBN(filter.Query)))
	}
	if filter.WorkId != nil {
		query.Where(manifestation.HasExpressionsWith(expression.WorkID(*filter.WorkId)))
	}
	if filter.ExpressionId != nil {
		query.Where(manifestation.HasExpressionsWith(expression.ID(*filter.ExpressionId)))
	}
	if filter.AgentId != nil || filter.Role != "" {
		query.Where(manifestation.HasContributionsWith(manifestationContributionBy(filter.AgentId, filter.Role)...))
	}
	return listed(ctx, query.Clone().Count, func() ([]*ent.Manifestation, error) {
		return withManifestationDetails(query).
			Order(manifestation.BySortKey(), manifestation.ByID()).
			Offset(page.Offset).
			Limit(page.Limit).
			All(ctx)
	})
}

// hasISBN matches nothing when the query is no ISBN.
func hasISBN(query string) predicate.Manifestation {
	isbn, err := identifiers.NormalizeISBN(query)
	if err != nil {
		return func(s *sql.Selector) { s.Where(sql.False()) }
	}
	return manifestation.HasIdentifiersWith(
		manifestationidentifier.SchemeEQ(identifiers.SchemeISBN),
		manifestationidentifier.Identifier(isbn),
	)
}

func manifestationContributionBy(agentId *uuid.UUID, role catalog.ManifestationRole) []predicate.ManifestationContribution {
	var predicates []predicate.ManifestationContribution
	if agentId != nil {
		predicates = append(predicates, manifestationcontribution.AgentID(*agentId))
	}
	if role != "" {
		predicates = append(predicates, manifestationcontribution.RoleEQ(role))
	}
	return predicates
}

func listed[T any](ctx context.Context, count func(context.Context) (int, error), items func() ([]T, error)) ([]T, int, error) {
	total, err := count(ctx)
	if err != nil {
		return nil, 0, err
	}
	found, err := items()
	if err != nil {
		return nil, 0, err
	}
	return found, total, nil
}

// withManifestationDetails loads what ManifestationFromEntity reads.
func withManifestationDetails(query *ent.ManifestationQuery) *ent.ManifestationQuery {
	return query.
		WithIdentifiers(func(q *ent.ManifestationIdentifierQuery) {
			q.Order(manifestationidentifier.ByScheme(), manifestationidentifier.ByIdentifier())
		}).
		WithContributions(func(q *ent.ManifestationContributionQuery) {
			q.WithAgent().Order(manifestationcontribution.ByPosition(sql.OrderNullsLast()), manifestationcontribution.ByID())
		}).
		WithExpressions(func(q *ent.ExpressionQuery) {
			q.WithWork(withAuthors).Order(expression.ByLanguage(), expression.ByID())
		})
}

// withAuthors loads what WorkSummaryFromEntity reads.
func withAuthors(query *ent.WorkQuery) {
	query.WithContributions(func(q *ent.WorkContributionQuery) {
		q.Where(workcontribution.RoleEQ(catalog.WorkRoleAuthor)).
			WithAgent().
			Order(workcontribution.ByPosition(sql.OrderNullsLast()), workcontribution.ByID())
	})
}

func GetManifestation(ctx context.Context, client *ent.Client, viewerId uuid.UUID, id uuid.UUID) (*ent.Manifestation, error) {
	return withManifestationDetails(client.Manifestation.Query()).
		Where(manifestation.ID(id), ManifestationVisibleTo(viewerId)).
		Only(ctx)
}

// WorkFilter narrows a listing of Works; zero fields do not filter. AgentId
// and Role match the Work's own contributions.
type WorkFilter struct {
	// Query matches a part of the title of the Work or of one of its
	// Expressions, such as a translated title, ignoring case, accents and
	// punctuation.
	Query   string
	AgentId *uuid.UUID
	Role    catalog.WorkRole
}

func ListWorks(ctx context.Context, client *ent.Client, viewerId uuid.UUID, filter WorkFilter, page Page) ([]*ent.Work, int, error) {
	query := client.Work.Query().Where(WorkVisibleTo(viewerId))
	if key := catalog.MatchKey(filter.Query); key != "" {
		query.Where(work.Or(
			work.TitleKeyContains(key),
			work.HasExpressionsWith(expression.TitleKeyContains(key), ExpressionVisibleTo(viewerId)),
		))
	}
	if filter.AgentId != nil || filter.Role != "" {
		query.Where(work.HasContributionsWith(workContributionBy(filter.AgentId, filter.Role)...))
	}
	return listed(ctx, query.Clone().Count, func() ([]*ent.Work, error) {
		return withWorkDetails(query).
			Order(work.BySortKey(), work.ByID()).
			Offset(page.Offset).
			Limit(page.Limit).
			All(ctx)
	})
}

func workContributionBy(agentId *uuid.UUID, role catalog.WorkRole) []predicate.WorkContribution {
	var predicates []predicate.WorkContribution
	if agentId != nil {
		predicates = append(predicates, workcontribution.AgentID(*agentId))
	}
	if role != "" {
		predicates = append(predicates, workcontribution.RoleEQ(role))
	}
	return predicates
}

// withWorkDetails loads what WorkFromEntity reads.
func withWorkDetails(query *ent.WorkQuery) *ent.WorkQuery {
	return query.WithContributions(func(q *ent.WorkContributionQuery) {
		q.WithAgent().Order(workcontribution.ByPosition(sql.OrderNullsLast()), workcontribution.ByID())
	})
}

func GetWork(ctx context.Context, client *ent.Client, viewerId uuid.UUID, id uuid.UUID) (*ent.Work, error) {
	return withWorkDetails(client.Work.Query()).
		Where(work.ID(id), WorkVisibleTo(viewerId)).
		Only(ctx)
}

// ExpressionFilter narrows a listing of Expressions; zero fields do not
// filter. AgentId and Role match the Expression's own contributions.
type ExpressionFilter struct {
	// Query matches a part of the title of the Expression or of its Work,
	// ignoring case, accents and punctuation.
	Query   string
	WorkId  *uuid.UUID
	AgentId *uuid.UUID
	Role    catalog.ExpressionRole
	// Language is a canonical BCP 47 tag.
	Language string
}

// ListExpressions sorts by the Work's title, then by language, so the
// translations of a work stay together.
func ListExpressions(ctx context.Context, client *ent.Client, viewerId uuid.UUID, filter ExpressionFilter, page Page) ([]*ent.Expression, int, error) {
	query := client.Expression.Query().Where(ExpressionVisibleTo(viewerId))
	if key := catalog.MatchKey(filter.Query); key != "" {
		query.Where(expression.Or(
			expression.TitleKeyContains(key),
			expression.HasWorkWith(work.TitleKeyContains(key)),
		))
	}
	if filter.WorkId != nil {
		query.Where(expression.WorkID(*filter.WorkId))
	}
	if filter.AgentId != nil || filter.Role != "" {
		query.Where(expression.HasContributionsWith(expressionContributionBy(filter.AgentId, filter.Role)...))
	}
	if filter.Language != "" {
		query.Where(expression.Language(filter.Language))
	}
	return listed(ctx, query.Clone().Count, func() ([]*ent.Expression, error) {
		return withExpressionDetails(query).
			Order(expression.ByWorkField(work.FieldSortKey), expression.ByLanguage(), expression.ByDateSort(sql.OrderNullsLast()), expression.ByID()).
			Offset(page.Offset).
			Limit(page.Limit).
			All(ctx)
	})
}

func expressionContributionBy(agentId *uuid.UUID, role catalog.ExpressionRole) []predicate.ExpressionContribution {
	var predicates []predicate.ExpressionContribution
	if agentId != nil {
		predicates = append(predicates, expressioncontribution.AgentID(*agentId))
	}
	if role != "" {
		predicates = append(predicates, expressioncontribution.RoleEQ(role))
	}
	return predicates
}

// withExpressionDetails loads what ExpressionFromEntity reads.
func withExpressionDetails(query *ent.ExpressionQuery) *ent.ExpressionQuery {
	return query.
		WithWork(withAuthors).
		WithContributions(func(q *ent.ExpressionContributionQuery) {
			q.WithAgent().Order(expressioncontribution.ByPosition(sql.OrderNullsLast()), expressioncontribution.ByID())
		})
}

func GetExpression(ctx context.Context, client *ent.Client, viewerId uuid.UUID, id uuid.UUID) (*ent.Expression, error) {
	return withExpressionDetails(client.Expression.Query()).
		Where(expression.ID(id), ExpressionVisibleTo(viewerId)).
		Only(ctx)
}

// AgentFilter narrows a listing of Agents; zero fields do not filter.
type AgentFilter struct {
	// Query matches a part of the name, the sort name or a variant name,
	// ignoring case, accents and punctuation.
	Query string
	Kind  agent.Kind
}

func ListAgents(ctx context.Context, client *ent.Client, viewerId uuid.UUID, filter AgentFilter, page Page) ([]*ent.Agent, int, error) {
	query := client.Agent.Query().Where(AgentVisibleTo(viewerId))
	if key := catalog.MatchKey(filter.Query); key != "" {
		query.Where(agent.Or(
			agent.NameKeyContains(key),
			agent.SortNameKeyContains(key),
			agent.HasVariantNamesWith(agentname.NameKeyContains(key)),
		))
	}
	if filter.Kind != "" {
		query.Where(agent.KindEQ(filter.Kind))
	}
	return listed(ctx, query.Clone().Count, func() ([]*ent.Agent, error) {
		return withAgentDetails(query).
			Order(agent.BySortKey(), agent.ByID()).
			Offset(page.Offset).
			Limit(page.Limit).
			All(ctx)
	})
}

// withAgentDetails loads what AgentFromEntity reads.
func withAgentDetails(query *ent.AgentQuery) *ent.AgentQuery {
	return query.WithNationalities().WithResidenceCountries().WithIdentifiers()
}

func GetAgent(ctx context.Context, client *ent.Client, viewerId uuid.UUID, id uuid.UUID) (*ent.Agent, error) {
	return withAgentDetails(client.Agent.Query()).
		Where(agent.ID(id), AgentVisibleTo(viewerId)).
		Only(ctx)
}

// ListExpressionsOfWork lists the Expressions of a Work the viewer sees, by
// language and date. The Work must be visible.
func ListExpressionsOfWork(ctx context.Context, client *ent.Client, viewerId uuid.UUID, workId uuid.UUID, page Page) ([]*ent.Expression, int, error) {
	if _, err := client.Work.Query().Where(work.ID(workId), WorkVisibleTo(viewerId)).OnlyID(ctx); err != nil {
		return nil, 0, err
	}
	query := client.Expression.Query().Where(expression.WorkID(workId), ExpressionVisibleTo(viewerId))
	return listed(ctx, query.Clone().Count, func() ([]*ent.Expression, error) {
		return withExpressionDetails(query).
			Order(expression.ByLanguage(), expression.ByDateSort(sql.OrderNullsLast()), expression.ByID()).
			Offset(page.Offset).
			Limit(page.Limit).
			All(ctx)
	})
}

// ListAgentNames lists the variant names of an Agent the viewer sees.
func ListAgentNames(ctx context.Context, client *ent.Client, viewerId uuid.UUID, agentId uuid.UUID, page Page) ([]*ent.AgentName, int, error) {
	if _, err := client.Agent.Query().Where(agent.ID(agentId), AgentVisibleTo(viewerId)).OnlyID(ctx); err != nil {
		return nil, 0, err
	}
	query := client.AgentName.Query().Where(agentname.AgentID(agentId))
	return listed(ctx, query.Clone().Count, func() ([]*ent.AgentName, error) {
		return query.
			Order(agentname.ByLanguage(), agentname.ByName(), agentname.ByID()).
			Offset(page.Offset).
			Limit(page.Limit).
			All(ctx)
	})
}

// ListAgentRelations lists the relations of an Agent the viewer sees, in
// both directions, leaving out those whose other end the viewer does not see.
func ListAgentRelations(ctx context.Context, client *ent.Client, viewerId uuid.UUID, agentId uuid.UUID, page Page) ([]*ent.AgentRelation, int, error) {
	if _, err := client.Agent.Query().Where(agent.ID(agentId), AgentVisibleTo(viewerId)).OnlyID(ctx); err != nil {
		return nil, 0, err
	}
	visible := AgentVisibleTo(viewerId)
	query := client.AgentRelation.Query().Where(agentrelation.Or(
		agentrelation.And(agentrelation.SourceID(agentId), agentrelation.HasTargetWith(visible)),
		agentrelation.And(agentrelation.TargetID(agentId), agentrelation.HasSourceWith(visible)),
	))
	return listed(ctx, query.Clone().Count, func() ([]*ent.AgentRelation, error) {
		return query.
			WithSource().
			WithTarget().
			Order(agentrelation.ByType(), agentrelation.ByBeginDateSort(sql.OrderNullsLast()), agentrelation.ByID()).
			Offset(page.Offset).
			Limit(page.Limit).
			All(ctx)
	})
}

// WithManifestationSummary loads what ManifestationSummaryFromEntity reads
// on a Document's Manifestation.
func WithManifestationSummary(query *ent.DocumentQuery) *ent.DocumentQuery {
	return query.WithManifestation(func(q *ent.ManifestationQuery) {
		q.WithExpressions(func(q *ent.ExpressionQuery) {
			q.WithWork(withAuthors).Order(expression.ByID())
		})
	})
}
