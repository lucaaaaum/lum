package annotations

import (
	"context"
	"strings"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/annotation"
	"lum/ent/annotationcollection"
	"lum/ent/predicate"
	appdocuments "lum/internal/application/documents"
	"lum/internal/domain/catalog"
)

// CollectionSort is the order of a listing of collections.
type CollectionSort string

const (
	// CollectionSortName goes by name.
	CollectionSortName CollectionSort = "name"
	// CollectionSortRecent starts with the one that holds the last highlight
	// made, a new one counting from its creation.
	CollectionSortRecent CollectionSort = "recent"
)

func (CollectionSort) Values() []string {
	return []string{string(CollectionSortName), string(CollectionSortRecent)}
}

// CollectionFilter narrows a listing of collections; zero fields leave it
// alone.
type CollectionFilter struct {
	// Query finds a part of the name, ignoring case, accents and punctuation.
	Query string
	// DocumentId keeps only the collections with a passage of this Document.
	DocumentId *uuid.UUID
	Sort       CollectionSort
}

// Collections lists viewer's collections. They are always their own: no one
// else sees them, not even the administrator.
func Collections(ctx context.Context, client *ent.Client, viewer *ent.User, filter CollectionFilter, page appdocuments.Page) ([]*ent.AnnotationCollection, int, error) {
	query := client.AnnotationCollection.Query().Where(annotationcollection.UserID(viewer.ID))
	if key := catalog.MatchKey(filter.Query); key != "" {
		query.Where(annotationcollection.NameKeyContains(key))
	}
	if filter.DocumentId != nil {
		query.Where(annotationcollection.HasAnnotationsWith(annotation.DocumentID(*filter.DocumentId), onVisibleDocument(viewer)))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	if filter.Sort == CollectionSortRecent {
		query.Order(lastUsedFirst)
	}
	found, err := query.
		Order(annotationcollection.ByNameKey(), annotationcollection.ByName(), annotationcollection.ByID()).
		Offset(page.Offset).
		Limit(page.Limit).
		All(ctx)
	return found, total, err
}

func lastUsedFirst(s *sql.Selector) {
	annotations := sql.Table(annotation.Table)
	lastUsed := sql.Select(sql.Max(annotations.C(annotation.FieldCreatedAt))).
		From(annotations).
		Where(sql.ColumnsEQ(annotations.C(annotation.FieldCollectionID), s.C(annotationcollection.FieldID)))
	s.OrderExpr(sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("COALESCE(").Wrap(func(b *sql.Builder) { b.Join(lastUsed) })
		b.Comma().Ident(s.C(annotationcollection.FieldCreatedAt)).WriteString(") DESC")
	}))
}

// Collection finds one of viewer's collections; another user's is not found.
func Collection(ctx context.Context, client *ent.Client, viewer *ent.User, collectionId uuid.UUID) (*ent.AnnotationCollection, error) {
	return client.AnnotationCollection.Query().
		Where(annotationcollection.ID(collectionId), annotationcollection.UserID(viewer.ID)).
		Only(ctx)
}

// AnnotationCount counts the passages of a collection of viewer's that they
// still reach.
func AnnotationCount(ctx context.Context, client *ent.Client, viewer *ent.User, c *ent.AnnotationCollection) (int, error) {
	return client.Annotation.Query().
		Where(annotation.CollectionID(c.ID), reachedBy(viewer)).
		Count(ctx)
}

// reachedBy keeps viewer's annotations on the Documents they still see and on
// those removed from the library; one on a Document its owner made private is
// hidden until they see it again.
func reachedBy(viewer *ent.User) predicate.Annotation {
	return annotation.Or(annotation.RemovedDocumentIDNotNil(), onVisibleDocument(viewer))
}

// Collected lists the passages of a collection of viewer's, the last one made
// first, that they still reach, with their Users, their collection and the
// summary of their Documents, or what is left of the removed ones.
func Collected(ctx context.Context, client *ent.Client, viewer *ent.User, c *ent.AnnotationCollection, page appdocuments.Page) ([]*ent.Annotation, int, error) {
	query := client.Annotation.Query().Where(annotation.CollectionID(c.ID), reachedBy(viewer))
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	found, err := query.
		WithUser().
		WithCollection().
		WithDocument(func(q *ent.DocumentQuery) { appdocuments.WithManifestationSummary(q) }).
		WithRemovedDocument().
		Order(annotation.ByCreatedAt(sql.OrderDesc()), annotation.ByID(sql.OrderDesc())).
		Offset(page.Offset).
		Limit(page.Limit).
		All(ctx)
	return found, total, err
}

// CollectionChanges holds what a user sets on a collection; nil fields stay
// as they are.
type CollectionChanges struct {
	Name *string
	// Color is an sRGB color in CSS hexadecimal notation, in any case.
	Color *string
}

func (c CollectionChanges) normalized() CollectionChanges {
	if c.Name != nil {
		name := strings.TrimSpace(*c.Name)
		c.Name = &name
	}
	if c.Color != nil {
		color := strings.ToLower(*c.Color)
		c.Color = &color
	}
	return c
}

// CreateCollection saves a new collection of viewer's, which needs both a
// name and a color.
func CreateCollection(ctx context.Context, client *ent.Client, viewer *ent.User, changes CollectionChanges) (*ent.AnnotationCollection, error) {
	changes = changes.normalized()
	return client.AnnotationCollection.Create().
		SetUserID(viewer.ID).
		SetName(*changes.Name).
		SetColor(*changes.Color).
		Save(ctx)
}

// UpdateCollection changes a collection's name or color.
func UpdateCollection(ctx context.Context, c *ent.AnnotationCollection, changes CollectionChanges) (*ent.AnnotationCollection, error) {
	changes = changes.normalized()
	return c.Update().SetNillableName(changes.Name).SetNillableColor(changes.Color).Save(ctx)
}

// DeleteCollection deletes a collection; its highlights stay, without one.
func DeleteCollection(ctx context.Context, client *ent.Client, c *ent.AnnotationCollection) error {
	return client.AnnotationCollection.DeleteOne(c).Exec(ctx)
}
