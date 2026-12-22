package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// ShelfEntry holds the schema definition for the ShelfEntry entity: a
// Document on a Shelf. Its created_at is when the Document was put there,
// which orders the shelf.
type ShelfEntry struct {
	ent.Schema
}

// Mixin of the ShelfEntry.
func (ShelfEntry) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the ShelfEntry.
func (ShelfEntry) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("shelf_id", uuid.UUID{}).Immutable(),
		field.UUID("document_id", uuid.UUID{}).Immutable(),
	}
}

// Edges of the ShelfEntry.
func (ShelfEntry) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("shelf", Shelf.Type).
			Ref("entries").
			Field("shelf_id").
			Unique().
			Required().
			Immutable(),
		edge.From("document", Document.Type).
			Ref("shelf_entries").
			Field("document_id").
			Unique().
			Required().
			Immutable(),
	}
}

// Indexes of the ShelfEntry.
func (ShelfEntry) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("shelf_id", "document_id").Unique(),
		index.Fields("document_id"),
	}
}
