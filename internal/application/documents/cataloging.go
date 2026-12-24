package documents

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/agent"
	"lum/ent/agentname"
	"lum/ent/expression"
	"lum/ent/manifestation"
	"lum/ent/manifestationidentifier"
	"lum/ent/work"
	"lum/ent/workcontribution"
	"lum/internal/domain/catalog"
	documentsdomain "lum/internal/domain/documents"
	"lum/internal/domain/identifiers"
)

// Catalog returns the Manifestation the metadata describes. One that already
// carries any of its identifiers is reused as it is, only learning the
// file's accessibility when it knew none; otherwise the
// Manifestation is created, under the Work and Expression it matches or new
// ones, with its contributors as Agents. It returns nil when the metadata has
// no title, since a Manifestation cannot exist without one.
//
// Matching prefers a duplicate, which a person can merge, over a wrong merge,
// which would spread to everything linked to it.
func Catalog(ctx context.Context, client *ent.Client, meta documentsdomain.Metadata) (*ent.Manifestation, error) {
	existing, err := findManifestation(ctx, client, meta.Identifiers)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, describeAccessibility(ctx, existing, meta.Accessibility)
	}
	title := meta.GetTitle()
	if title == "" {
		return nil, nil
	}

	credits, err := resolveCredits(ctx, client, meta)
	if err != nil {
		return nil, err
	}
	w, err := findOrCreateWork(ctx, client, title, credits[catalog.LevelWork])
	if err != nil {
		return nil, err
	}
	e, err := findOrCreateExpression(ctx, client, w, meta.Languages, credits[catalog.LevelExpression])
	if err != nil {
		return nil, err
	}
	return createManifestation(ctx, client, meta, title, e, credits[catalog.LevelManifestation])
}

// The ISBN is tried first because it is the identifier editions most often
// share; any other identifier the file carries is as exact.
func findManifestation(ctx context.Context, client *ent.Client, ids []documentsdomain.Identifier) (*ent.Manifestation, error) {
	ordered := slices.Clone(ids)
	slices.SortStableFunc(ordered, func(a, b documentsdomain.Identifier) int {
		return isbnFirst(a) - isbnFirst(b)
	})
	for _, id := range ordered {
		found, err := client.Manifestation.Query().
			Where(manifestation.HasIdentifiersWith(
				manifestationidentifier.SchemeEQ(identifiers.Scheme(id.Scheme)),
				manifestationidentifier.IdentifierEQ(id.Value),
			)).
			First(ctx)
		if err == nil {
			return found, nil
		}
		if !ent.IsNotFound(err) {
			return nil, fmt.Errorf("failed to query manifestation by %s: %w", id.Scheme, err)
		}
	}
	return nil, nil
}

func isbnFirst(id documentsdomain.Identifier) int {
	if id.Scheme == string(identifiers.SchemeISBN) {
		return 0
	}
	return 1
}

// credit is one contribution to create: an agent with one role, at the level
// catalog.CreditFor placed it, and the name the file printed for them.
type credit struct {
	agent      *ent.Agent
	creditedAs string
	catalog.Credit
}

func (c credit) sameAs(other credit) bool {
	return c.agent.ID == other.agent.ID && c.Role == other.Role && c.RelatorCode == other.RelatorCode
}

// resolveCredits groups every role of every contributor by level, in the
// file's order, with the publisher last. The same agent in the same role is
// kept once, since two spellings of a name can resolve to one agent.
func resolveCredits(ctx context.Context, client *ent.Client, meta documentsdomain.Metadata) (map[catalog.Level][]credit, error) {
	fileHasAuthor := slices.ContainsFunc(meta.Contributors, func(c documentsdomain.Contributor) bool {
		return slices.ContainsFunc(c.Roles, func(r documentsdomain.Role) bool { return r.Value == "aut" })
	})
	credits := map[catalog.Level][]credit{}
	add := func(c credit) {
		if !slices.ContainsFunc(credits[c.Level], c.sameAs) {
			credits[c.Level] = append(credits[c.Level], c)
		}
	}
	for _, contributor := range meta.Contributors {
		a, err := findOrCreateAgent(ctx, client, contributor.Name, contributor.SortName, agent.KindPerson)
		if err != nil {
			return nil, err
		}
		for _, role := range contributor.Roles {
			add(credit{
				agent:      a,
				creditedAs: contributor.Name,
				Credit:     catalog.CreditFor(role.Value, contributor.Creator, fileHasAuthor),
			})
		}
	}
	if meta.Publisher != "" {
		a, err := findOrCreateAgent(ctx, client, meta.Publisher, "", agent.KindOrganization)
		if err != nil {
			return nil, err
		}
		add(credit{
			agent:      a,
			creditedAs: meta.Publisher,
			Credit:     catalog.Credit{Level: catalog.LevelManifestation, Role: string(catalog.ManifestationRolePublisher)},
		})
	}
	return credits, nil
}

// An agent matches when the name or the sort name the file gives equals, as
// a catalog.MatchKey, the agent's name, sort name or one of its variant
// names. Similar names never match: "Jorge Amado" is not "Jorge Amaral".
// Homonyms resolve to the oldest agent.
func findOrCreateAgent(ctx context.Context, client *ent.Client, name, sortName string, kind agent.Kind) (*ent.Agent, error) {
	keys := []string{catalog.MatchKey(name)}
	if sortName != "" {
		keys = append(keys, catalog.MatchKey(sortName))
	}
	found, err := client.Agent.Query().
		Where(agent.Or(
			agent.NameKeyIn(keys...),
			agent.SortNameKeyIn(keys...),
			agent.HasVariantNamesWith(agentname.NameKeyIn(keys...)),
		)).
		Order(ent.Asc(agent.FieldID)).
		First(ctx)
	if err == nil {
		return found, nil
	}
	if !ent.IsNotFound(err) {
		return nil, fmt.Errorf("failed to query agent %q: %w", name, err)
	}
	created, err := client.Agent.Create().
		SetName(name).
		SetNillableSortName(nonEmpty(sortName)).
		SetKind(kind).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create agent %q: %w", name, err)
	}
	return created, nil
}

// A Work matches when its title has the same catalog.MatchKey and it shares
// an author with the file. Titles alone repeat ("Poemas"), so a file with no
// author always gets a new Work, as does a translation under another title.
func findOrCreateWork(ctx context.Context, client *ent.Client, title string, credits []credit) (*ent.Work, error) {
	var authorIds []uuid.UUID
	for _, c := range credits {
		if c.Role == string(catalog.WorkRoleAuthor) {
			authorIds = append(authorIds, c.agent.ID)
		}
	}
	if len(authorIds) > 0 {
		found, err := client.Work.Query().
			Where(
				work.TitleKeyEQ(catalog.MatchKey(title)),
				work.HasContributionsWith(
					workcontribution.RoleEQ(catalog.WorkRoleAuthor),
					workcontribution.AgentIDIn(authorIds...),
				),
			).
			Order(ent.Asc(work.FieldID)).
			First(ctx)
		if err == nil {
			return found, nil
		}
		if !ent.IsNotFound(err) {
			return nil, fmt.Errorf("failed to query work %q: %w", title, err)
		}
	}

	created, err := client.Work.Create().SetTitle(title).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create work %q: %w", title, err)
	}
	for position, c := range positioned(credits) {
		err := client.WorkContribution.Create().
			SetWork(created).
			SetAgent(c.agent).
			SetRole(catalog.WorkRole(c.Role)).
			SetRelatorCode(c.RelatorCode).
			SetNillableCreditedAs(creditedAs(c)).
			SetPosition(position).
			Exec(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to credit %q on work %q: %w", c.agent.Name, title, err)
		}
	}
	return created, nil
}

// positioned numbers credits in the file's order (ONIX SequenceNumber),
// giving an agent with several roles the same position for each.
func positioned(credits []credit) func(yield func(int, credit) bool) {
	return func(yield func(int, credit) bool) {
		positions := map[uuid.UUID]int{}
		for _, c := range credits {
			position, seen := positions[c.agent.ID]
			if !seen {
				position = len(positions) + 1
				positions[c.agent.ID] = position
			}
			if !yield(position, c) {
				return
			}
		}
	}
}

// credited_as records the name as printed only when it differs from the
// agent's own.
func creditedAs(c credit) *string {
	if c.creditedAs == c.agent.Name {
		return nil
	}
	return &c.creditedAs
}

// An Expression matches when it realizes the Work in the same language with
// the same Expression-level credits: two English translations differ by their
// translator. Without a language there is nothing to compare, so the file
// gets a new Expression.
func findOrCreateExpression(ctx context.Context, client *ent.Client, w *ent.Work, languages []string, credits []credit) (*ent.Expression, error) {
	if len(languages) > 0 {
		candidates, err := w.QueryExpressions().
			Where(expression.LanguageEQ(languages[0])).
			WithContributions().
			Order(ent.Asc(expression.FieldID)).
			All(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to query expressions of work %q: %w", w.Title, err)
		}
		for _, candidate := range candidates {
			if sameCredits(candidate.Edges.Contributions, credits) {
				return candidate, nil
			}
		}
	}

	create := client.Expression.Create().SetWork(w)
	if len(languages) > 0 {
		create.SetLanguage(languages[0])
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create expression of work %q: %w", w.Title, err)
	}
	for position, c := range positioned(credits) {
		err := client.ExpressionContribution.Create().
			SetExpression(created).
			SetAgent(c.agent).
			SetRole(catalog.ExpressionRole(c.Role)).
			SetRelatorCode(c.RelatorCode).
			SetNillableCreditedAs(creditedAs(c)).
			SetPosition(position).
			Exec(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to credit %q on an expression of work %q: %w", c.agent.Name, w.Title, err)
		}
	}
	return created, nil
}

func sameCredits(contributions []*ent.ExpressionContribution, credits []credit) bool {
	if len(contributions) != len(credits) {
		return false
	}
	for _, c := range credits {
		if !slices.ContainsFunc(contributions, func(existing *ent.ExpressionContribution) bool {
			return existing.AgentID == c.agent.ID && string(existing.Role) == c.Role && existing.RelatorCode == c.RelatorCode
		}) {
			return false
		}
	}
	return true
}

func createManifestation(ctx context.Context, client *ent.Client, meta documentsdomain.Metadata, title string, e *ent.Expression, credits []credit) (*ent.Manifestation, error) {
	create := client.Manifestation.Create().
		SetTitle(title).
		SetNillableSubtitle(nonEmpty(meta.Subtitle)).
		SetNillableDescription(nonEmpty(truncate(meta.Description, maxDescriptionLength))).
		SetNillablePublicationDate(nonEmpty(meta.Date)).
		AddExpressions(e)
	if meta.Description != "" {
		create.SetDescriptionSource(cmp.Or(meta.DescriptionSource, documentsdomain.DescriptionFromFile))
	}
	if !meta.Accessibility.Empty() {
		create = withAccessibility(create, meta.Accessibility)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create manifestation %q: %w", title, err)
	}
	for _, id := range meta.Identifiers {
		err := client.ManifestationIdentifier.Create().
			SetManifestation(created).
			SetScheme(identifiers.Scheme(id.Scheme)).
			SetIdentifier(id.Value).
			Exec(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to add %s %q to manifestation %q: %w", id.Scheme, id.Value, title, err)
		}
	}
	for position, c := range positioned(credits) {
		err := client.ManifestationContribution.Create().
			SetManifestation(created).
			SetAgent(c.agent).
			SetRole(catalog.ManifestationRole(c.Role)).
			SetRelatorCode(c.RelatorCode).
			SetNillableCreditedAs(creditedAs(c)).
			SetPosition(position).
			Exec(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to credit %q on manifestation %q: %w", c.agent.Name, title, err)
		}
	}
	return created, nil
}

// maxDescriptionLength matches the Manifestation's description column, in bytes:
// a longer blurb is cut rather than failing the whole upload.
const maxDescriptionLength = 4000

func truncate(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	cut := 0
	for i := range s {
		if i > maxBytes {
			break
		}
		cut = i
	}
	return s[:cut]
}

// Unknown values stay NULL, never "".
func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

type accessibilitySetter[T any] interface {
	SetAccessibility(documentsdomain.Accessibility) T
	SetReadableWithoutSight(bool) T
	SetPrerecordedAudio(bool) T
	SetHazardFree(bool) T
}

// withAccessibility stores what the file says of its accessibility, with
// what documents are filtered by.
func withAccessibility[T accessibilitySetter[T]](builder T, a documentsdomain.Accessibility) T {
	return builder.
		SetAccessibility(a).
		SetReadableWithoutSight(a.ReadableWithoutSight()).
		SetPrerecordedAudio(a.PrerecordedAudio()).
		SetHazardFree(a.HazardFree())
}

func describeAccessibility(ctx context.Context, m *ent.Manifestation, a documentsdomain.Accessibility) error {
	if a.Empty() || !m.Accessibility.Empty() {
		return nil
	}
	if err := withAccessibility(m.Update(), a).Exec(ctx); err != nil {
		return fmt.Errorf("failed to describe the accessibility of manifestation %q: %w", m.Title, err)
	}
	return nil
}
