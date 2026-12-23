// Package annotations holds the use cases of annotations: the passages users
// highlight in Documents, their notes and their bookmarks.
package annotations

import (
	"context"
	"errors"
	"slices"
	"strings"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/annotation"
	"lum/ent/collectionentry"
	"lum/ent/predicate"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/users"
	"lum/internal/domain/annotations"
	"lum/internal/domain/auth"
	"lum/internal/domain/sharing"
)

// Policies are the instance settings that decide whose annotations a user
// sees.
type Policies struct {
	Annotations sharing.AnnotationVisibility
	Users       auth.UserVisibility
}

// VisibleTo restricts a query to the annotations viewer may see on Documents
// they see: their own always, and another user's when the instance lets users
// choose, that user made it public, and the viewer sees the account. The
// administrator gets no exception.
func VisibleTo(viewer *ent.User, policies Policies) predicate.Annotation {
	own := annotation.UserID(viewer.ID)
	if policies.Annotations == sharing.AnnotationVisibilityPrivate {
		return annotation.And(onVisibleDocument(viewer), own)
	}
	return annotation.And(
		onVisibleDocument(viewer),
		annotation.Or(
			own,
			annotation.And(
				annotation.VisibilityEQ(sharing.Public),
				annotation.HasUserWith(users.VisibleTo(viewer, policies.Users)),
			),
		),
	)
}

func onVisibleDocument(viewer *ent.User) predicate.Annotation {
	return annotation.HasDocumentWith(appdocuments.VisibleTo(viewer.ID))
}

// Summary counts the annotations of a Document a user sees.
type Summary struct {
	Own int
	// Others counts what other users made public, and OtherUsers who made it.
	Others, OtherUsers int
}

// Summarize counts the annotations viewer sees on a Document. What others keep
// private is never counted, so nobody learns that it exists.
func Summarize(ctx context.Context, client *ent.Client, viewer *ent.User, policies Policies, documentId uuid.UUID) (Summary, error) {
	own, err := client.Annotation.Query().
		Where(annotation.DocumentID(documentId), annotation.UserID(viewer.ID)).
		Count(ctx)
	if err != nil {
		return Summary{}, err
	}
	var others []struct {
		Annotations int
		Users       int
	}
	err = client.Annotation.Query().
		Where(annotation.DocumentID(documentId), annotation.UserIDNEQ(viewer.ID), VisibleTo(viewer, policies)).
		Aggregate(ent.As(ent.Count(), "annotations"), distinctUsers).
		Scan(ctx, &others)
	if err != nil {
		return Summary{}, err
	}
	return Summary{Own: own, Others: others[0].Annotations, OtherUsers: others[0].Users}, nil
}

func distinctUsers(s *sql.Selector) string {
	return sql.As(sql.Count(sql.Distinct(s.C(annotation.FieldUserID))), "users")
}

// Sort is the order of a listing of annotations.
type Sort string

const (
	// SortPosition follows the book, from its start to its end.
	SortPosition Sort = "position"
	// SortNewest starts with the last one made.
	SortNewest Sort = "newest"
)

func (Sort) Values() []string {
	return []string{string(SortPosition), string(SortNewest)}
}

// Filter narrows a listing of annotations; zero fields leave it alone.
type Filter struct {
	// UnitIds keeps only the annotations in these units, so a reader asks only
	// about what it shows.
	UnitIds    []string
	Motivation annotations.Motivation
	// Owned keeps only viewer's own annotations when true, and only other
	// users' when false.
	Owned *bool
	// CollectionIds keeps only viewer's own annotations in any of these
	// collections.
	CollectionIds []uuid.UUID
	Sort          Sort
}

// List lists the annotations viewer sees on a Document, with their Users and
// collections.
func List(ctx context.Context, client *ent.Client, viewer *ent.User, policies Policies, documentId uuid.UUID, filter Filter, page appdocuments.Page) ([]*ent.Annotation, int, error) {
	query := client.Annotation.Query().Where(annotation.DocumentID(documentId), VisibleTo(viewer, policies))
	if len(filter.UnitIds) > 0 {
		query.Where(annotation.UnitIDIn(filter.UnitIds...))
	}
	if filter.Motivation != "" {
		query.Where(annotation.MotivationEQ(filter.Motivation))
	}
	if filter.Owned != nil {
		if *filter.Owned {
			query.Where(annotation.UserID(viewer.ID))
		} else {
			query.Where(annotation.UserIDNEQ(viewer.ID))
		}
	}
	if len(filter.CollectionIds) > 0 {
		query.Where(annotation.UserID(viewer.ID), annotation.HasCollectionEntriesWith(collectionentry.CollectionIDIn(filter.CollectionIds...)))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	if filter.Sort == SortNewest {
		query.Order(annotation.ByCreatedAt(sql.OrderDesc()), annotation.ByID(sql.OrderDesc()))
	} else {
		query.Order(annotation.ByTotalProgression(), annotation.ByID())
	}
	found, err := withCollections(query.WithUser()).Offset(page.Offset).Limit(page.Limit).All(ctx)
	return found, total, err
}

// withCollections loads the collections of each annotation, in the order
// they were put in, as Collections reads them.
func withCollections(query *ent.AnnotationQuery) *ent.AnnotationQuery {
	return query.WithCollectionEntries(func(q *ent.CollectionEntryQuery) {
		q.WithCollection().Order(collectionentry.ByCreatedAt(), collectionentry.ByID())
	})
}

// collectionsIn gives the collections of an annotation loaded by List, Find,
// Create or Update, in the order they were put in.
func collectionsIn(a *ent.Annotation) []*ent.AnnotationCollection {
	collections := make([]*ent.AnnotationCollection, 0, len(a.Edges.CollectionEntries))
	for _, entry := range a.Edges.CollectionEntries {
		collections = append(collections, entry.Edges.Collection)
	}
	return collections
}

// Target is the passage or the place an annotation is about.
type Target struct {
	UnitId string
	// Cfi is an EPUB CFI from the unit's root: a range for a highlight, a
	// point for a bookmark; empty for a unit without one, as a PDF's page.
	Cfi string
	// Exact, Prefix and Suffix are the passage and the text around it, after
	// the W3C TextQuoteSelector.
	Exact, Prefix, Suffix string
	// Progression and TotalProgression are the fractions of the unit and of
	// the whole book before the place.
	Progression, TotalProgression float64
}

// Draft is an annotation about to be made.
type Draft struct {
	Motivation annotations.Motivation
	Body       string
	// Visibility nil takes the user's default.
	Visibility *sharing.Visibility
	// CollectionIds are the user's collections the highlight goes in, in this
	// order; none leaves it out of every one.
	CollectionIds []uuid.UUID
	Target        Target
}

var (
	// ErrNothingQuoted is returned for a highlight that quotes no text.
	ErrNothingQuoted = errors.New("a highlight must quote the passage it marks")
	// ErrBookmarkPublic is returned for a bookmark shown to others.
	ErrBookmarkPublic = errors.New("a bookmark is always private")
	// ErrPublicForbidden is returned for an annotation made public while the
	// instance keeps them all private.
	ErrPublicForbidden = errors.New("this instance keeps every annotation private")
	// ErrBookmarkCollected is returned for a bookmark put in a collection.
	ErrBookmarkCollected = errors.New("only a highlight goes in a collection")
	// ErrNoCollection is returned for a collection the user does not have.
	ErrNoCollection = errors.New("the user has no such collection")
	// ErrCollectionOfAnotherDocument is returned for a highlight put in a
	// collection that belongs to another Document alone.
	ErrCollectionOfAnotherDocument = errors.New("the collection belongs to another document")
	// ErrSetAndCleared is returned for a change that both sets the
	// collections and clears them, whose meaning is unclear.
	ErrSetAndCleared = errors.New("a field cannot be both set and cleared")
	// ErrBookmarkMoved is returned for a new passage given to a bookmark,
	// which marks a place rather than a passage.
	ErrBookmarkMoved = errors.New("only a highlight's passage changes")
	// ErrAnotherUnit is returned for a highlight taken to another unit than
	// the one it is in.
	ErrAnotherUnit = errors.New("a highlight stays in the unit it is in")
	// ErrNotOwner is returned for a change to another user's annotation.
	ErrNotOwner = errors.New("only who made an annotation may change it")
)

// Create saves an annotation of viewer's on a Document they see.
func Create(ctx context.Context, client *ent.Client, viewer *ent.User, policies Policies, documentId uuid.UUID, draft Draft) (*ent.Annotation, error) {
	if draft.Motivation == annotations.Highlighting && strings.TrimSpace(draft.Target.Exact) == "" {
		return nil, ErrNothingQuoted
	}
	visibility, err := visibilityOf(ctx, client, viewer, policies, draft)
	if err != nil {
		return nil, err
	}
	collections, err := collectionsOf(ctx, client, viewer, documentId, draft.Motivation, draft.CollectionIds)
	if err != nil {
		return nil, err
	}
	created, err := client.Annotation.Create().
		SetUserID(viewer.ID).
		SetDocumentID(documentId).
		SetMotivation(draft.Motivation).
		SetVisibility(visibility).
		SetBody(strings.TrimSpace(draft.Body)).
		SetUnitID(draft.Target.UnitId).
		SetCfi(draft.Target.Cfi).
		SetExact(draft.Target.Exact).
		SetPrefix(draft.Target.Prefix).
		SetSuffix(draft.Target.Suffix).
		SetProgression(draft.Target.Progression).
		SetTotalProgression(draft.Target.TotalProgression).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	created.Edges.User = viewer
	created.Edges.CollectionEntries, err = putIn(ctx, client, created, collections)
	return created, err
}

// putIn puts an annotation in collections, in this order.
func putIn(ctx context.Context, client *ent.Client, a *ent.Annotation, collections []*ent.AnnotationCollection) ([]*ent.CollectionEntry, error) {
	if len(collections) == 0 {
		return nil, nil
	}
	builders := make([]*ent.CollectionEntryCreate, 0, len(collections))
	for _, c := range collections {
		builders = append(builders, client.CollectionEntry.Create().SetAnnotationID(a.ID).SetCollectionID(c.ID))
	}
	entries, err := client.CollectionEntry.CreateBulk(builders...).Save(ctx)
	if err != nil {
		return nil, err
	}
	for i, entry := range entries {
		entry.Edges.Collection = collections[i]
	}
	return entries, nil
}

// While the instance keeps annotations private, a user's public default does
// not apply, so lifting that never publishes what they wrote meanwhile.
func visibilityOf(ctx context.Context, client *ent.Client, viewer *ent.User, policies Policies, draft Draft) (sharing.Visibility, error) {
	if draft.Visibility != nil {
		return *draft.Visibility, mayShow(draft.Motivation, policies, *draft.Visibility)
	}
	if draft.Motivation == annotations.Bookmarking || policies.Annotations == sharing.AnnotationVisibilityPrivate {
		return sharing.Private, nil
	}
	settings, err := users.Settings(ctx, client, viewer.ID)
	if err != nil {
		return "", err
	}
	return settings.DefaultAnnotationVisibility, nil
}

func mayShow(motivation annotations.Motivation, policies Policies, visibility sharing.Visibility) error {
	switch {
	case visibility != sharing.Public:
		return nil
	case motivation == annotations.Bookmarking:
		return ErrBookmarkPublic
	case policies.Annotations == sharing.AnnotationVisibilityPrivate:
		return ErrPublicForbidden
	default:
		return nil
	}
}

// collectionsOf finds the collections a highlight on a Document goes in, in
// the order given, once each. Every one must be viewer's own and span every
// Document or belong to that one.
func collectionsOf(ctx context.Context, client *ent.Client, viewer *ent.User, documentId uuid.UUID, motivation annotations.Motivation, collectionIds []uuid.UUID) ([]*ent.AnnotationCollection, error) {
	if len(collectionIds) == 0 {
		return nil, nil
	}
	if motivation == annotations.Bookmarking {
		return nil, ErrBookmarkCollected
	}
	collections := make([]*ent.AnnotationCollection, 0, len(collectionIds))
	for _, collectionId := range collectionIds {
		if slices.ContainsFunc(collections, func(c *ent.AnnotationCollection) bool { return c.ID == collectionId }) {
			continue
		}
		found, err := Collection(ctx, client, viewer, collectionId)
		if ent.IsNotFound(err) {
			return nil, ErrNoCollection
		}
		if err != nil {
			return nil, err
		}
		if found.RemovedDocumentID != nil || (found.DocumentID != nil && *found.DocumentID != documentId) {
			return nil, ErrCollectionOfAnotherDocument
		}
		collections = append(collections, found)
	}
	return collections, nil
}

// Find finds an annotation viewer sees on a Document; any other is not found.
func Find(ctx context.Context, client *ent.Client, viewer *ent.User, policies Policies, documentId, annotationId uuid.UUID) (*ent.Annotation, error) {
	query := client.Annotation.Query().
		Where(annotation.ID(annotationId), annotation.DocumentID(documentId), VisibleTo(viewer, policies)).
		WithUser()
	return withCollections(query).Only(ctx)
}

// Field names what a user may clear on an annotation.
type Field string

const FieldCollections Field = "collections"

func (Field) Values() []string {
	return []string{string(FieldCollections)}
}

// Changes holds what the user changes on an annotation; nil fields stay as
// they are.
type Changes struct {
	// Body empty removes the note.
	Body       *string
	Visibility *sharing.Visibility
	// CollectionIds, when not empty, are every collection the highlight is
	// in afterwards: it leaves the others and stays where it was in those it
	// keeps.
	CollectionIds []uuid.UUID
	Clear         []Field
	// Target is the passage a highlight marks now, stretched or narrowed
	// within its unit.
	Target *Target
}

// Update changes an annotation of viewer's, found with its collections.
func Update(ctx context.Context, client *ent.Client, viewer *ent.User, policies Policies, a *ent.Annotation, changes Changes) (*ent.Annotation, error) {
	if a.UserID != viewer.ID {
		return nil, ErrNotOwner
	}
	if changes.Visibility != nil {
		if err := mayShow(a.Motivation, policies, *changes.Visibility); err != nil {
			return nil, err
		}
	}
	if changes.Target != nil {
		if err := mayMove(a, *changes.Target); err != nil {
			return nil, err
		}
	}
	leaves := slices.Contains(changes.Clear, FieldCollections)
	if leaves && len(changes.CollectionIds) > 0 {
		return nil, ErrSetAndCleared
	}
	collections, err := collectionsOf(ctx, client, viewer, *a.DocumentID, a.Motivation, changes.CollectionIds)
	if err != nil {
		return nil, err
	}
	update := a.Update().SetNillableVisibility(changes.Visibility)
	if changes.Body != nil {
		update.SetBody(strings.TrimSpace(*changes.Body))
	}
	if t := changes.Target; t != nil {
		update.SetCfi(t.Cfi).
			SetExact(t.Exact).
			SetPrefix(t.Prefix).
			SetSuffix(t.Suffix).
			SetProgression(t.Progression).
			SetTotalProgression(t.TotalProgression)
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	updated.Edges.User = viewer
	updated.Edges.CollectionEntries = a.Edges.CollectionEntries
	if leaves || len(collections) > 0 {
		updated.Edges.CollectionEntries, err = regroup(ctx, client, updated, collections)
	}
	return updated, err
}

// regroup leaves a highlight in exactly these collections, keeping the
// entries of those it was already in, so it keeps its place in them.
func regroup(ctx context.Context, client *ent.Client, a *ent.Annotation, collections []*ent.AnnotationCollection) ([]*ent.CollectionEntry, error) {
	kept := make([]*ent.CollectionEntry, 0, len(collections))
	var left []uuid.UUID
	for _, entry := range a.Edges.CollectionEntries {
		if slices.ContainsFunc(collections, func(c *ent.AnnotationCollection) bool { return c.ID == entry.CollectionID }) {
			kept = append(kept, entry)
		} else {
			left = append(left, entry.ID)
		}
	}
	if len(left) > 0 {
		if _, err := client.CollectionEntry.Delete().Where(collectionentry.IDIn(left...)).Exec(ctx); err != nil {
			return nil, err
		}
	}
	var joined []*ent.AnnotationCollection
	for _, c := range collections {
		if !slices.ContainsFunc(kept, func(entry *ent.CollectionEntry) bool { return entry.CollectionID == c.ID }) {
			joined = append(joined, c)
		}
	}
	added, err := putIn(ctx, client, a, joined)
	return append(kept, added...), err
}

// A highlight's passage may grow or shrink, as a reader corrects where it
// starts or ends, but stays in its unit, whose id is what the reader asks
// annotations by.
func mayMove(a *ent.Annotation, target Target) error {
	switch {
	case a.Motivation != annotations.Highlighting:
		return ErrBookmarkMoved
	case target.UnitId != a.UnitID:
		return ErrAnotherUnit
	case strings.TrimSpace(target.Exact) == "":
		return ErrNothingQuoted
	default:
		return nil
	}
}

// Delete deletes an annotation of viewer's.
func Delete(ctx context.Context, client *ent.Client, viewer *ent.User, a *ent.Annotation) error {
	if a.UserID != viewer.ID {
		return ErrNotOwner
	}
	return client.Annotation.DeleteOne(a).Exec(ctx)
}
