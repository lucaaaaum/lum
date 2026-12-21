// Package shelves holds the use cases of shelves: named groups of Documents a
// user, or the administrator for the whole instance, puts together.
package shelves

import (
	"context"
	"errors"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/document"
	"lum/ent/predicate"
	"lum/ent/shelf"
	"lum/ent/shelfentry"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/users"
	"lum/internal/domain/auth"
	"lum/internal/domain/catalog"
	"lum/internal/domain/sharing"
)

// VisibleTo restricts a query to the shelves viewer may see: their own, the
// instance's, and the public ones of the accounts they see. The administrator
// gets no exception for another user's private shelf.
func VisibleTo(viewer *ent.User, policy auth.UserVisibility) predicate.Shelf {
	return shelf.Or(
		shelf.OwnerIDIsNil(),
		shelf.OwnerID(viewer.ID),
		shelf.And(
			shelf.VisibilityEQ(sharing.Public),
			shelf.HasOwnerWith(users.VisibleTo(viewer, policy)),
		),
	)
}

// Editable tells whether viewer may change a shelf, its Documents included:
// its owner may, and the administrator may change the instance's.
func Editable(viewer *ent.User, s *ent.Shelf) bool {
	if s.OwnerID == nil {
		return viewer.Role == auth.RoleAdmin
	}
	return *s.OwnerID == viewer.ID
}

// EditableBy is Editable as a predicate, for queries.
func EditableBy(viewer *ent.User) predicate.Shelf {
	if viewer.Role == auth.RoleAdmin {
		return shelf.Or(shelf.OwnerID(viewer.ID), shelf.OwnerIDIsNil())
	}
	return shelf.OwnerID(viewer.ID)
}

// notEditableBy is the complement of EditableBy, which shelf.Not is not:
// SQL would leave out the shelves without an owner.
func notEditableBy(viewer *ent.User) predicate.Shelf {
	if viewer.Role == auth.RoleAdmin {
		return shelf.OwnerIDNEQ(viewer.ID)
	}
	return shelf.Or(shelf.OwnerIDIsNil(), shelf.OwnerIDNEQ(viewer.ID))
}

// Filter narrows a listing of shelves; zero fields leave it alone.
type Filter struct {
	OwnerId *uuid.UUID
	// Instance keeps only the instance's shelves when true, and only the
	// users' when false.
	Instance *bool
	// DocumentId keeps only the shelves a Document is on.
	DocumentId *uuid.UUID
	// Query finds a part of the name, ignoring case, accents and punctuation.
	Query string
	// Editable keeps only the shelves viewer may change when true, and only
	// those they may not when false.
	Editable *bool
	// Owned keeps only viewer's own shelves when true, and only other users'
	// when false; the instance's are neither.
	Owned *bool
	// Ids keeps only these shelves, so a screen can ask about those it shows.
	Ids []uuid.UUID
}

// List lists the shelves viewer sees: the instance's first, then their own,
// then the others', each by name.
func List(ctx context.Context, client *ent.Client, viewer *ent.User, policy auth.UserVisibility, filter Filter, page appdocuments.Page) ([]*ent.Shelf, int, error) {
	query := client.Shelf.Query().Where(VisibleTo(viewer, policy))
	if filter.OwnerId != nil {
		query.Where(shelf.OwnerID(*filter.OwnerId))
	}
	if filter.Instance != nil {
		if *filter.Instance {
			query.Where(shelf.OwnerIDIsNil())
		} else {
			query.Where(shelf.OwnerIDNotNil())
		}
	}
	if filter.DocumentId != nil {
		query.Where(shelf.HasEntriesWith(shelfentry.DocumentID(*filter.DocumentId)))
	}
	if key := catalog.MatchKey(filter.Query); key != "" {
		query.Where(shelf.NameKeyContains(key))
	}
	if filter.Editable != nil {
		if *filter.Editable {
			query.Where(EditableBy(viewer))
		} else {
			query.Where(notEditableBy(viewer))
		}
	}
	if filter.Owned != nil {
		if *filter.Owned {
			query.Where(shelf.OwnerID(viewer.ID))
		} else {
			query.Where(shelf.OwnerIDNEQ(viewer.ID), shelf.OwnerIDNotNil())
		}
	}
	if len(filter.Ids) > 0 {
		query.Where(shelf.IDIn(filter.Ids...))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	shelves, err := query.
		Order(nearestFirst(viewer.ID), shelf.ByName(), shelf.ByID()).
		Offset(page.Offset).
		Limit(page.Limit).
		All(ctx)
	return shelves, total, err
}

func nearestFirst(viewerId uuid.UUID) shelf.OrderOption {
	return func(s *sql.Selector) {
		owner := s.C(shelf.FieldOwnerID)
		s.OrderExpr(sql.Expr("CASE WHEN "+owner+" IS NULL THEN 0 WHEN "+owner+" = ? THEN 1 ELSE 2 END", viewerId))
	}
}

// Find finds a shelf viewer sees; any other is not found.
func Find(ctx context.Context, client *ent.Client, viewer *ent.User, policy auth.UserVisibility, shelfId uuid.UUID) (*ent.Shelf, error) {
	return client.Shelf.Query().Where(shelf.ID(shelfId), VisibleTo(viewer, policy)).Only(ctx)
}

// DocumentCount counts the Documents on a shelf that viewer sees, which on
// another user's shelf may be fewer than it holds.
func DocumentCount(ctx context.Context, client *ent.Client, viewer *ent.User, s *ent.Shelf) (int, error) {
	return client.ShelfEntry.Query().
		Where(shelfentry.ShelfID(s.ID), shelfentry.HasDocumentWith(appdocuments.VisibleTo(viewer.ID))).
		Count(ctx)
}

// Changes holds what a user sets on a shelf; nil fields stay as they are, and
// an empty description removes it.
type Changes struct {
	Name        *string
	Description *string
	Visibility  *sharing.Visibility
}

// Create saves a new shelf: viewer's, or the instance's when instance is
// true, which only the administrator may create and every user sees. A
// shelf that does not choose its visibility takes the owner's default.
func Create(ctx context.Context, client *ent.Client, viewer *ent.User, instance bool, changes Changes) (*ent.Shelf, error) {
	create := client.Shelf.Create().
		SetName(*changes.Name).
		SetNillableDescription(emptyAsNil(changes.Description))
	if instance {
		if viewer.Role != auth.RoleAdmin {
			return nil, ErrNotEditable
		}
		return create.SetVisibility(sharing.Public).Save(ctx)
	}
	visibility := changes.Visibility
	if visibility == nil {
		settings, err := users.Settings(ctx, client, viewer.ID)
		if err != nil {
			return nil, err
		}
		visibility = &settings.DefaultShelfVisibility
	}
	return create.SetOwnerID(viewer.ID).SetVisibility(*visibility).Save(ctx)
}

func emptyAsNil(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
}

// Update changes a shelf viewer may edit. The instance's shelves stay public.
func Update(ctx context.Context, viewer *ent.User, s *ent.Shelf, changes Changes) (*ent.Shelf, error) {
	if !Editable(viewer, s) {
		return nil, ErrNotEditable
	}
	update := s.Update().SetNillableName(changes.Name)
	if changes.Description != nil {
		if *changes.Description == "" {
			update.ClearDescription()
		} else {
			update.SetDescription(*changes.Description)
		}
	}
	if s.OwnerID != nil {
		update.SetNillableVisibility(changes.Visibility)
	}
	return update.Save(ctx)
}

// Delete removes a shelf viewer may edit; its Documents stay where they are.
func Delete(ctx context.Context, client *ent.Client, viewer *ent.User, s *ent.Shelf) error {
	if !Editable(viewer, s) {
		return ErrNotEditable
	}
	return client.Shelf.DeleteOne(s).Exec(ctx)
}

// Put puts a Document viewer sees on a shelf they may edit; one already there
// stays as it was. A Document viewer does not see is not found.
func Put(ctx context.Context, client *ent.Client, viewer *ent.User, s *ent.Shelf, documentId uuid.UUID) error {
	if !Editable(viewer, s) {
		return ErrNotEditable
	}
	if _, err := client.Document.Query().Where(document.ID(documentId), appdocuments.VisibleTo(viewer.ID)).OnlyID(ctx); err != nil {
		return err
	}
	there, err := client.ShelfEntry.Query().Where(shelfentry.ShelfID(s.ID), shelfentry.DocumentID(documentId)).Exist(ctx)
	if err != nil || there {
		return err
	}
	return client.ShelfEntry.Create().SetShelfID(s.ID).SetDocumentID(documentId).Exec(ctx)
}

// Remove takes a Document off a shelf viewer may edit, whether or not they
// still see it.
func Remove(ctx context.Context, client *ent.Client, viewer *ent.User, s *ent.Shelf, documentId uuid.UUID) error {
	if !Editable(viewer, s) {
		return ErrNotEditable
	}
	_, err := client.ShelfEntry.Delete().
		Where(shelfentry.ShelfID(s.ID), shelfentry.DocumentID(documentId)).
		Exec(ctx)
	return err
}

// ErrNotEditable is returned when a user changes a shelf they see but may
// not change: another user's, or the instance's when they are not its
// administrator.
var ErrNotEditable = errors.New("only the shelf's owner may change it")
