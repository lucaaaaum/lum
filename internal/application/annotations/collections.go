package annotations

import (
	"context"
	"strings"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/annotation"
	"lum/ent/annotationcollection"
	"lum/ent/collectionentry"
	"lum/ent/predicate"
	appdocuments "lum/internal/application/documents"
	"lum/internal/domain/catalog"
)

// CollectionSort is the order of a listing of collections.
type CollectionSort string

const (
	// CollectionSortName goes by name.
	CollectionSortName CollectionSort = "name"
	// CollectionSortRecent starts with the one a highlight was last put in, a
	// new one counting from its creation.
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
	// UsableIn keeps only the collections a highlight of this Document may go
	// in: those that span every Document and the Document's own.
	UsableIn *uuid.UUID
	Sort     CollectionSort
}

// Collections lists viewer's collections, with their Documents as
// CollectionFromEntity needs them. They are always their own: no one else sees
// them, not even the administrator.
func Collections(ctx context.Context, client *ent.Client, viewer *ent.User, filter CollectionFilter, page appdocuments.Page) ([]*ent.AnnotationCollection, int, error) {
	query := client.AnnotationCollection.Query().Where(annotationcollection.UserID(viewer.ID), collectionReachedBy(viewer))
	if key := catalog.MatchKey(filter.Query); key != "" {
		query.Where(annotationcollection.NameKeyContains(key))
	}
	if filter.DocumentId != nil {
		query.Where(annotationcollection.HasEntriesWith(
			collectionentry.HasAnnotationWith(annotation.DocumentID(*filter.DocumentId), onVisibleDocument(viewer)),
		))
	}
	if filter.UsableIn != nil {
		query.Where(annotationcollection.Or(
			spansEveryDocument(),
			annotationcollection.DocumentID(*filter.UsableIn),
		))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	if filter.Sort == CollectionSortRecent {
		query.Order(lastUsedFirst)
	}
	found, err := withDocument(query).
		Order(annotationcollection.ByNameKey(), annotationcollection.ByName(), annotationcollection.ByID()).
		Offset(page.Offset).
		Limit(page.Limit).
		All(ctx)
	return found, total, err
}

// collectionReachedBy keeps the collections that span every Document, those
// of a Document viewer sees and those of one removed from the library; one of
// a Document its owner made private is hidden until they see it again.
func collectionReachedBy(viewer *ent.User) predicate.AnnotationCollection {
	return annotationcollection.Or(
		annotationcollection.DocumentIDIsNil(),
		annotationcollection.HasDocumentWith(appdocuments.VisibleTo(viewer.ID)),
	)
}

func spansEveryDocument() predicate.AnnotationCollection {
	return annotationcollection.And(
		annotationcollection.DocumentIDIsNil(),
		annotationcollection.RemovedDocumentIDIsNil(),
	)
}

func lastUsedFirst(s *sql.Selector) {
	entries := sql.Table(collectionentry.Table)
	lastUsed := sql.Select(sql.Max(entries.C(collectionentry.FieldCreatedAt))).
		From(entries).
		Where(sql.ColumnsEQ(entries.C(collectionentry.FieldCollectionID), s.C(annotationcollection.FieldID)))
	s.OrderExpr(sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("COALESCE(").Wrap(func(b *sql.Builder) { b.Join(lastUsed) })
		b.Comma().Ident(s.C(annotationcollection.FieldCreatedAt)).WriteString(") DESC")
	}))
}

func withDocument(query *ent.AnnotationCollectionQuery) *ent.AnnotationCollectionQuery {
	return query.
		WithDocument(func(q *ent.DocumentQuery) { appdocuments.WithManifestationSummary(q) }).
		WithRemovedDocument()
}

// Collection finds one of viewer's collections, with its Document as
// CollectionFromEntity needs it; another user's is not found, nor one of a
// Document viewer no longer sees.
func Collection(ctx context.Context, client *ent.Client, viewer *ent.User, collectionId uuid.UUID) (*ent.AnnotationCollection, error) {
	return withDocument(client.AnnotationCollection.Query()).
		Where(annotationcollection.ID(collectionId), annotationcollection.UserID(viewer.ID), collectionReachedBy(viewer)).
		Only(ctx)
}

// AnnotationCount counts the passages of a collection of viewer's that they
// still reach.
func AnnotationCount(ctx context.Context, client *ent.Client, viewer *ent.User, c *ent.AnnotationCollection) (int, error) {
	return client.CollectionEntry.Query().
		Where(collectionentry.CollectionID(c.ID), collectionentry.HasAnnotationWith(reachedBy(viewer))).
		Count(ctx)
}

// reachedBy keeps viewer's annotations on the Documents they still see and on
// those removed from the library; one on a Document its owner made private is
// hidden until they see it again.
func reachedBy(viewer *ent.User) predicate.Annotation {
	return annotation.Or(annotation.RemovedDocumentIDNotNil(), onVisibleDocument(viewer))
}

// Collected lists the passages of a collection of viewer's that they still
// reach, the last one put in first, with their Users, their collections and
// the summary of their Documents, or what is left of the removed ones.
func Collected(ctx context.Context, client *ent.Client, viewer *ent.User, c *ent.AnnotationCollection, page appdocuments.Page) ([]*ent.Annotation, int, error) {
	query := client.CollectionEntry.Query().
		Where(collectionentry.CollectionID(c.ID), collectionentry.HasAnnotationWith(reachedBy(viewer)))
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	entries, err := query.
		WithAnnotation(func(q *ent.AnnotationQuery) {
			withCollections(q.WithUser()).
				WithDocument(func(q *ent.DocumentQuery) { appdocuments.WithManifestationSummary(q) }).
				WithRemovedDocument()
		}).
		Order(collectionentry.ByCreatedAt(sql.OrderDesc()), collectionentry.ByID(sql.OrderDesc())).
		Offset(page.Offset).
		Limit(page.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	found := make([]*ent.Annotation, 0, len(entries))
	for _, entry := range entries {
		found = append(found, entry.Edges.Annotation)
	}
	return found, total, nil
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
// name and a color. documentId makes it belong to that Document alone, which
// the caller has checked viewer sees; nil makes it span every Document.
func CreateCollection(ctx context.Context, client *ent.Client, viewer *ent.User, documentId *uuid.UUID, changes CollectionChanges) (*ent.AnnotationCollection, error) {
	changes = changes.normalized()
	created, err := client.AnnotationCollection.Create().
		SetUserID(viewer.ID).
		SetNillableDocumentID(documentId).
		SetName(*changes.Name).
		SetColor(*changes.Color).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return Collection(ctx, client, viewer, created.ID)
}

// UpdateCollection changes the name or the color of a collection of viewer's.
func UpdateCollection(ctx context.Context, client *ent.Client, viewer *ent.User, c *ent.AnnotationCollection, changes CollectionChanges) (*ent.AnnotationCollection, error) {
	changes = changes.normalized()
	if err := c.Update().SetNillableName(changes.Name).SetNillableColor(changes.Color).Exec(ctx); err != nil {
		return nil, err
	}
	return Collection(ctx, client, viewer, c.ID)
}

// DeleteCollection deletes a collection; its highlights stay, in the other
// collections they are in, if any.
func DeleteCollection(ctx context.Context, client *ent.Client, c *ent.AnnotationCollection) error {
	return client.AnnotationCollection.DeleteOne(c).Exec(ctx)
}
