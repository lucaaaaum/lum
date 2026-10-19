package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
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
	return nil
}

// Edges of the Document.
func (Document) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("manifestation", Manifestation.Type).Ref("documents").Unique(),
		edge.From("owner", User.Type).Ref("documents").Unique(),
	}
}
