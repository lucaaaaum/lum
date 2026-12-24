package documents

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/agent"
	"lum/ent/manifestation"
	"lum/ent/manifestationidentifier"
	"lum/ent/workcontribution"
	"lum/internal/domain/catalog"
	documentsdomain "lum/internal/domain/documents"
	"lum/internal/domain/identifiers"
)

// LookupQuery is what an external source is asked about a Manifestation: its
// ISBN, or its title and first author when it has none. Nothing else leaves
// the server.
func LookupQuery(ctx context.Context, client *ent.Client, manifestationId uuid.UUID) (documentsdomain.MetadataQuery, error) {
	m, err := client.Manifestation.Query().
		Where(manifestation.IDEQ(manifestationId)).
		WithIdentifiers().
		Only(ctx)
	if err != nil {
		return documentsdomain.MetadataQuery{}, err
	}
	for _, id := range m.Edges.Identifiers {
		if id.Scheme == identifiers.SchemeISBN {
			return documentsdomain.MetadataQuery{ISBN: id.Identifier}, nil
		}
	}
	query := documentsdomain.MetadataQuery{Title: m.Title}
	author, err := m.QueryExpressions().QueryWork().QueryContributions().
		Where(workcontribution.RoleEQ(catalog.WorkRoleAuthor)).
		Order(ent.Asc(workcontribution.FieldPosition)).
		QueryAgent().
		First(ctx)
	if err == nil {
		query.Author = author.Name
	} else if !ent.IsNotFound(err) {
		return documentsdomain.MetadataQuery{}, err
	}
	return query, nil
}

// Enrich fills in what the Manifestation, its Expression and its Work still
// lack from what an external source returned. It never overwrites a value the
// file or a person set, so running it twice changes nothing.
func Enrich(ctx context.Context, client *ent.Client, manifestationId uuid.UUID, meta documentsdomain.Metadata) error {
	meta.CleanAndFormat()
	m, err := client.Manifestation.Query().
		Where(manifestation.IDEQ(manifestationId)).
		WithExpressions(func(q *ent.ExpressionQuery) { q.WithWork() }).
		Only(ctx)
	if err != nil {
		return err
	}
	if err := enrichManifestation(ctx, client, m, meta); err != nil {
		return err
	}
	// An omnibus edition embodies several expressions, and the file's
	// metadata cannot tell which one the source's data belongs to.
	if len(m.Edges.Expressions) != 1 {
		return nil
	}
	e := m.Edges.Expressions[0]
	if e.Language == "und" && len(meta.Languages) > 0 {
		if err := e.Update().SetLanguage(meta.Languages[0]).Exec(ctx); err != nil {
			return fmt.Errorf("failed to set the language of an expression of %q: %w", m.Title, err)
		}
	}
	return enrichWork(ctx, client, e.Edges.Work, meta)
}

func enrichManifestation(ctx context.Context, client *ent.Client, m *ent.Manifestation, meta documentsdomain.Metadata) error {
	update := m.Update()
	if m.Subtitle == "" && meta.Subtitle != "" {
		update.SetSubtitle(meta.Subtitle)
	}
	if m.Description == "" && meta.Description != "" {
		update.SetDescription(truncate(meta.Description, maxDescriptionLength)).
			SetNillableDescriptionSource(knownSource(meta.DescriptionSource))
	}
	if m.PublicationDate == "" && meta.Date != "" {
		update.SetPublicationDate(meta.Date)
	}
	if err := update.Exec(ctx); err != nil {
		return fmt.Errorf("failed to enrich manifestation %q: %w", m.Title, err)
	}
	if err := addMissingIdentifiers(ctx, client, m, meta.Identifiers); err != nil {
		return err
	}
	return addMissingPublisher(ctx, client, m, meta.Publisher)
}

func knownSource(source documentsdomain.DescriptionSource) *documentsdomain.DescriptionSource {
	if source == "" {
		return nil
	}
	return &source
}

// An identifier another Manifestation already carries is left alone: the
// source may group editions the catalog keeps apart.
func addMissingIdentifiers(ctx context.Context, client *ent.Client, m *ent.Manifestation, ids []documentsdomain.Identifier) error {
	for _, id := range ids {
		taken, err := client.ManifestationIdentifier.Query().
			Where(
				manifestationidentifier.SchemeEQ(identifiers.Scheme(id.Scheme)),
				manifestationidentifier.IdentifierEQ(id.Value),
			).
			Exist(ctx)
		if err != nil {
			return err
		}
		if taken {
			continue
		}
		err = client.ManifestationIdentifier.Create().
			SetManifestation(m).
			SetScheme(identifiers.Scheme(id.Scheme)).
			SetIdentifier(id.Value).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("failed to add %s %q to manifestation %q: %w", id.Scheme, id.Value, m.Title, err)
		}
	}
	return nil
}

func addMissingPublisher(ctx context.Context, client *ent.Client, m *ent.Manifestation, publisher string) error {
	if publisher == "" {
		return nil
	}
	contributions, err := m.QueryContributions().All(ctx)
	if err != nil {
		return err
	}
	for _, c := range contributions {
		if c.Role == catalog.ManifestationRolePublisher {
			return nil
		}
	}
	a, err := findOrCreateAgent(ctx, client, publisher, "", agent.KindOrganization)
	if err != nil {
		return err
	}
	err = client.ManifestationContribution.Create().
		SetManifestation(m).
		SetAgent(a).
		SetRole(catalog.ManifestationRolePublisher).
		SetNillableCreditedAs(creditedAs(credit{agent: a, creditedAs: publisher})).
		SetPosition(nextPosition(contributions)).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to credit publisher %q on manifestation %q: %w", publisher, m.Title, err)
	}
	return nil
}

func nextPosition(contributions []*ent.ManifestationContribution) int {
	last := 0
	for _, c := range contributions {
		last = max(last, c.Position)
	}
	return last + 1
}

func enrichWork(ctx context.Context, client *ent.Client, w *ent.Work, meta documentsdomain.Metadata) error {
	update := w.Update()
	if w.OriginDate == "" && meta.OriginDate != "" {
		update.SetOriginDate(meta.OriginDate)
	}
	if w.Description == "" && meta.WorkDescription != "" {
		update.SetDescription(truncate(meta.WorkDescription, maxDescriptionLength)).
			SetNillableDescriptionSource(knownSource(meta.WorkDescriptionSource))
	}
	if err := update.Exec(ctx); err != nil {
		return fmt.Errorf("failed to enrich work %q: %w", w.Title, err)
	}
	return addMissingAuthors(ctx, client, w, meta.Contributors)
}

// Authors are only added to a Work that has none: one with authors already
// says who wrote it, and the source may spell them differently.
func addMissingAuthors(ctx context.Context, client *ent.Client, w *ent.Work, contributors []documentsdomain.Contributor) error {
	hasAuthor, err := w.QueryContributions().
		Where(workcontribution.RoleEQ(catalog.WorkRoleAuthor)).
		Exist(ctx)
	if err != nil || hasAuthor {
		return err
	}
	credited := map[uuid.UUID]bool{}
	for _, c := range contributors {
		if !hasRole(c, "aut") {
			continue
		}
		a, err := findOrCreateAgent(ctx, client, c.Name, c.SortName, agent.KindPerson)
		if err != nil {
			return err
		}
		if credited[a.ID] {
			continue
		}
		credited[a.ID] = true
		err = client.WorkContribution.Create().
			SetWork(w).
			SetAgent(a).
			SetRole(catalog.WorkRoleAuthor).
			SetNillableCreditedAs(creditedAs(credit{agent: a, creditedAs: c.Name})).
			SetPosition(len(credited)).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("failed to credit author %q on work %q: %w", c.Name, w.Title, err)
		}
	}
	return nil
}

func hasRole(c documentsdomain.Contributor, code string) bool {
	for _, role := range c.Roles {
		if role.Value == code {
			return true
		}
	}
	return false
}
