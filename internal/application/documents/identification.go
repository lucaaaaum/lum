package documents

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/document"
	"lum/ent/expression"
	"lum/ent/manifestation"
	"lum/ent/manifestationidentifier"
	"lum/ent/predicate"
	"lum/ent/work"
	"lum/internal/domain/auth"
	documentsdomain "lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

// ErrNoTitle is returned for a publication its catalog gives no title, which
// a Manifestation cannot exist without.
var ErrNoTitle = errors.New("the publication has no title")

// IdentifiableBy restricts a query to the Documents viewer may identify, the
// predicate form of sharing.IdentificationPolicy.Permits.
func IdentifiableBy(viewer *ent.User, policy sharing.IdentificationPolicy) predicate.Document {
	isAdmin := viewer.Role == auth.RoleAdmin
	if policy.Permits(isAdmin, false, false) {
		return VisibleTo(viewer.ID)
	}
	var permitted []predicate.Document
	if policy.Permits(isAdmin, true, false) {
		permitted = append(permitted, document.OwnerID(viewer.ID))
	}
	if policy.Permits(isAdmin, false, true) {
		permitted = append(permitted, document.OthersMayIdentify(true))
	}
	if len(permitted) == 0 {
		return document.IDIn()
	}
	return document.And(VisibleTo(viewer.ID), document.Or(permitted...))
}

// Identify makes a Document a copy of the publication a person chose for it,
// completed with what its file says, and returns its Manifestation.
//
// The person's word replaces what lum cataloged on its own: a record that
// describes the chosen publication is written again, for every Document on
// it, as long as each is one the person may identify. A record that also
// describes someone else's Document only gains what it lacks, so nobody
// changes the book another user sees. What the Document leaves behind is
// removed once no Document is on it.
func Identify(ctx context.Context, client *ent.Client, d *ent.Document, chosen, file documentsdomain.Metadata, identifiable predicate.Document) (*ent.Manifestation, error) {
	chosen.CleanAndFormat()
	if chosen.GetTitle() == "" {
		return nil, ErrNoTitle
	}
	file.CleanAndFormat()
	chosen.CompleteFromFile(file)

	if err := client.Document.UpdateOneID(d.ID).ClearManifestationID().Exec(ctx); err != nil {
		return nil, err
	}
	if d.ManifestationID != nil {
		if err := discardUnused(ctx, client, *d.ManifestationID); err != nil {
			return nil, err
		}
	}
	superseded, err := supersede(ctx, client, &chosen, identifiable)
	if err != nil {
		return nil, err
	}
	m, err := Catalog(ctx, client, chosen)
	if err != nil {
		return nil, err
	}
	if err := Enrich(ctx, client, m.ID, chosen); err != nil {
		return nil, err
	}
	if err := client.Document.UpdateOneID(d.ID).SetManifestationID(m.ID).Exec(ctx); err != nil {
		return nil, err
	}
	for _, id := range superseded {
		if err := client.Document.Update().Where(document.ManifestationID(id)).SetManifestationID(m.ID).Exec(ctx); err != nil {
			return nil, err
		}
		if err := discardUnused(ctx, client, id); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// supersede makes way for a new record of the chosen publication: the
// Manifestations that carry its identifiers lose them, unless one describes a
// Document the person may not identify, which Catalog then reuses. It returns
// those that still have Documents to move.
func supersede(ctx context.Context, client *ent.Client, chosen *documentsdomain.Metadata, identifiable predicate.Document) ([]uuid.UUID, error) {
	var superseded []uuid.UUID
	for {
		existing, err := findManifestation(ctx, client, chosen.Identifiers)
		if err != nil || existing == nil {
			return superseded, err
		}
		// A Document without an owner is seen by no one, so it holds nothing
		// back.
		shared, err := client.Document.Query().
			Where(document.ManifestationID(existing.ID), document.OwnerIDNotNil(), document.Not(identifiable)).
			Exist(ctx)
		if err != nil || shared {
			return superseded, err
		}
		if chosen.Accessibility.Empty() {
			chosen.Accessibility = existing.Accessibility
		}
		_, err = client.ManifestationIdentifier.Delete().
			Where(manifestationidentifier.ManifestationID(existing.ID)).
			Exec(ctx)
		if err != nil {
			return nil, err
		}
		if err := discardUnused(ctx, client, existing.ID); err != nil {
			return nil, err
		}
		superseded = append(superseded, existing.ID)
	}
}

// discardUnused removes a Manifestation no Document is on, with the
// Expressions and Works that existed only for it, so a wrong guess neither
// lingers in the catalog nor claims the next upload. Agents stay: they may
// have a profile, and whether orphans go is not decided.
func discardUnused(ctx context.Context, client *ent.Client, manifestationId uuid.UUID) error {
	used, err := client.Document.Query().Where(document.ManifestationID(manifestationId)).Exist(ctx)
	if err != nil || used {
		return err
	}
	expressions, err := client.Expression.Query().
		Where(expression.HasManifestationsWith(manifestation.ID(manifestationId))).
		All(ctx)
	if err != nil {
		return err
	}
	if _, err := client.Manifestation.Delete().Where(manifestation.ID(manifestationId)).Exec(ctx); err != nil {
		return fmt.Errorf("failed to remove an unused manifestation: %w", err)
	}
	for _, e := range expressions {
		_, err := client.Expression.Delete().
			Where(expression.ID(e.ID), expression.Not(expression.HasManifestations())).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("failed to remove an unused expression: %w", err)
		}
		_, err = client.Work.Delete().
			Where(work.ID(e.WorkID), work.Not(work.HasExpressions())).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("failed to remove an unused work: %w", err)
		}
	}
	return nil
}
