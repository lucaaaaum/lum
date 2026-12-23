package schema

import (
	"context"
	"errors"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	gen "lum/ent"
	"lum/ent/hook"
	"lum/internal/domain/annotations"
)

// CollectionEntry holds the schema definition for the CollectionEntry
// entity: a highlight in an AnnotationCollection. A highlight may be in
// several, as a W3C Web Annotation may be in several collections. Its
// created_at is when the highlight was put there, which orders the
// collection.
type CollectionEntry struct {
	ent.Schema
}

// Mixin of the CollectionEntry.
func (CollectionEntry) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the CollectionEntry.
func (CollectionEntry) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("collection_id", uuid.UUID{}).Immutable(),
		field.UUID("annotation_id", uuid.UUID{}).Immutable(),
	}
}

// Edges of the CollectionEntry.
func (CollectionEntry) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("collection", AnnotationCollection.Type).
			Ref("entries").
			Field("collection_id").
			Unique().
			Required().
			Immutable(),
		edge.From("annotation", Annotation.Type).
			Ref("collection_entries").
			Field("annotation_id").
			Unique().
			Required().
			Immutable(),
	}
}

// Indexes of the CollectionEntry.
func (CollectionEntry) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("collection_id", "annotation_id").Unique(),
		index.Fields("collection_id", "created_at"),
		index.Fields("annotation_id"),
	}
}

// ErrBookmarkCollected is returned for a bookmark put in a collection, which
// gathers passages, and a bookmark marks none.
var ErrBookmarkCollected = errors.New("only a highlight goes in a collection")

// Hooks of the CollectionEntry.
func (CollectionEntry) Hooks() []ent.Hook {
	return []ent.Hook{
		hook.On(func(next ent.Mutator) ent.Mutator {
			return hook.CollectionEntryFunc(func(ctx context.Context, m *gen.CollectionEntryMutation) (gen.Value, error) {
				annotationId, ok := m.AnnotationID()
				if !ok {
					return next.Mutate(ctx, m)
				}
				collected, err := m.Client().Annotation.Get(ctx, annotationId)
				if err != nil {
					return nil, err
				}
				if collected.Motivation != annotations.Highlighting {
					return nil, ErrBookmarkCollected
				}
				return next.Mutate(ctx, m)
			})
		}, ent.OpCreate),
	}
}
