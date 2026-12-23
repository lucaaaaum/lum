package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// RemovedDocument holds the schema definition for the RemovedDocument entity:
// what is left of a Document its owner removed while it had Annotations, or
// AnnotationCollections of its own, so their users still know which book they
// are about.
type RemovedDocument struct {
	ent.Schema
}

// Mixin of the RemovedDocument.
func (RemovedDocument) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the RemovedDocument.
func (RemovedDocument) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").MaxLen(titleMaxLen).Optional().Immutable(),
		field.Strings("authors").Optional().Immutable(),
		// The digest of the File it had, which recognizes the same bytes if
		// they are ever added again.
		field.String("sha256").MaxLen(64).Immutable(),
	}
}

// Edges of the RemovedDocument.
func (RemovedDocument) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("annotations", Annotation.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("annotation_collections", AnnotationCollection.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}
