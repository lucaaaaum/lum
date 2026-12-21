package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"lum/internal/domain/sharing"
)

// Shelf holds the schema definition for the Shelf entity: a named group of
// Documents a user, or the instance, puts together, such as "To read on the
// trip" or "Book club". A Document may sit on any number of shelves. A Shelf
// without an owner belongs to the instance: the administrator keeps it, and
// every user sees it.
type Shelf struct {
	ent.Schema
}

// Mixin of the Shelf.
func (Shelf) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		MatchKeyMixin{Field: "name", MaxLen: 200},
	}
}

// Fields of the Shelf.
func (Shelf) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("owner_id", uuid.UUID{}).
			Optional().
			Nillable().
			Immutable(),
		field.String("name").
			MaxLen(100).
			NotEmpty(),
		field.String("description").
			MaxLen(4000).
			Optional(),
		// Who besides the owner sees the shelf. Each user still sees on it
		// only the Documents they see.
		field.Enum("visibility").
			GoType(sharing.Visibility("")).
			Default(string(sharing.Private)),
	}
}

// Edges of the Shelf.
func (Shelf) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", User.Type).
			Ref("shelves").
			Field("owner_id").
			Unique().
			Immutable(),
		edge.To("entries", ShelfEntry.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes of the Shelf.
func (Shelf) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("owner_id", "name"),
	}
}

// Annotations of the Shelf.
func (Shelf) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			// The instance's shelves are there for every user.
			"shelf_instance_public": "owner_id IS NOT NULL OR visibility = 'public'",
		}),
	}
}
