package annotations

import (
	"context"
	"errors"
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

// CollectionScope is where a collection takes highlights from.
type CollectionScope string

const (
	// ScopeEveryDocument is a collection that spans every Document.
	ScopeEveryDocument CollectionScope = "every_document"
	// ScopeOneDocument is a collection of one Document alone, removed from
	// the library or not.
	ScopeOneDocument CollectionScope = "one_document"
)

func (CollectionScope) Values() []string {
	return []string{string(ScopeEveryDocument), string(ScopeOneDocument)}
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
	// Scope keeps only the collections of that scope; empty keeps them all.
	Scope CollectionScope
	Sort  CollectionSort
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
	switch filter.Scope {
	case ScopeEveryDocument:
		query.Where(spansEveryDocument())
	case ScopeOneDocument:
		query.Where(annotationcollection.Not(spansEveryDocument()))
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

var (
	// ErrPassagesInSeveralDocuments is returned for narrowing a collection
	// whose passages are not all in one Document the user sees.
	ErrPassagesInSeveralDocuments = errors.New("the passages of the collection are not all in one document")
	// ErrNarrowedToAnotherDocument is returned for narrowing a collection to
	// a Document other than the one its passages are in.
	ErrNarrowedToAnotherDocument = errors.New("the passages of the collection are in another document")
	// ErrNarrowedWithoutDocument is returned for narrowing a collection with
	// no passage without naming the Document.
	ErrNarrowedWithoutDocument = errors.New("a collection with no passage is narrowed to a document named")
)

// ChangeScope widens a collection of viewer's to every Document, or narrows
// it to the one Document its passages are in. documentId names that Document,
// which only a collection with no passage needs, and which the caller has
// checked viewer sees. A name already taken where the collection goes answers
// a constraint error.
func ChangeScope(ctx context.Context, client *ent.Client, viewer *ent.User, c *ent.AnnotationCollection, scope CollectionScope, documentId *uuid.UUID) (*ent.AnnotationCollection, error) {
	switch {
	case scope == ScopeEveryDocument && !spansEvery(c):
		if err := c.Update().ClearDocumentID().ClearRemovedDocumentID().Exec(ctx); err != nil {
			return nil, err
		}
	case scope == ScopeOneDocument && spansEvery(c):
		target, err := narrowedTo(ctx, client, viewer, c, documentId)
		if err != nil {
			return nil, err
		}
		if err := c.Update().SetDocumentID(target).Exec(ctx); err != nil {
			return nil, err
		}
	case scope == ScopeOneDocument && documentId != nil && (c.DocumentID == nil || *c.DocumentID != *documentId):
		return nil, ErrNarrowedToAnotherDocument
	}
	return Collection(ctx, client, viewer, c.ID)
}

func spansEvery(c *ent.AnnotationCollection) bool {
	return c.DocumentID == nil && c.RemovedDocumentID == nil
}

func narrowedTo(ctx context.Context, client *ent.Client, viewer *ent.User, c *ent.AnnotationCollection, documentId *uuid.UUID) (uuid.UUID, error) {
	sole, err := PassagesDocument(ctx, client, viewer, c)
	if err != nil {
		return uuid.Nil, err
	}
	switch {
	case sole == nil && documentId == nil:
		return uuid.Nil, ErrNarrowedWithoutDocument
	case sole == nil:
		return *documentId, nil
	case documentId != nil && *documentId != *sole:
		return uuid.Nil, ErrNarrowedToAnotherDocument
	}
	return *sole, nil
}

// PassagesDocument gives the one Document every passage of a collection is
// in, when it spans every Document and viewer sees that Document: the one it
// can be narrowed to. It gives nil for a collection with no passage, and
// ErrPassagesInSeveralDocuments for one whose passages are in several, in a
// removed one or in one viewer no longer sees.
func PassagesDocument(ctx context.Context, client *ent.Client, viewer *ent.User, c *ent.AnnotationCollection) (*uuid.UUID, error) {
	passages := client.Annotation.Query().
		Where(annotation.HasCollectionEntriesWith(collectionentry.CollectionID(c.ID)))
	removed, err := passages.Clone().Where(annotation.RemovedDocumentIDNotNil()).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if removed {
		return nil, ErrPassagesInSeveralDocuments
	}
	var documentIds []struct {
		DocumentId uuid.UUID `json:"document_id"`
	}
	err = passages.Clone().Where(annotation.DocumentIDNotNil()).
		Unique(true).
		Limit(2).
		Select(annotation.FieldDocumentID).
		Scan(ctx, &documentIds)
	if err != nil {
		return nil, err
	}
	switch len(documentIds) {
	case 0:
		return nil, nil
	case 1:
	default:
		return nil, ErrPassagesInSeveralDocuments
	}
	visible, err := passages.Clone().Where(onVisibleDocument(viewer)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, ErrPassagesInSeveralDocuments
	}
	return &documentIds[0].DocumentId, nil
}

// DeleteCollection deletes a collection; its highlights stay, in the other
// collections they are in, if any.
func DeleteCollection(ctx context.Context, client *ent.Client, c *ent.AnnotationCollection) error {
	return client.AnnotationCollection.DeleteOne(c).Exec(ctx)
}
