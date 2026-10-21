package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Document holds the schema definition for the Document entity.
type Document struct {
	ent.Schema
}

// Mixin of the Document.
func (Document) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the Document.
func (Document) Fields() []ent.Field {
	return []ent.Field{
		field.String("description").MaxLen(4000).Optional(),
		field.String("original_filename").MaxLen(255).Optional().Immutable(),
	}
}

// Edges of the Document.
func (Document) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("file", File.Type).Ref("documents").Unique().Required(),
		edge.From("manifestation", Manifestation.Type).Ref("documents").Unique(),
		edge.From("owner", User.Type).Ref("documents").Unique(),
	}
}
