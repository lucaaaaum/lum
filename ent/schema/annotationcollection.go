package schema

import (
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// AnnotationCollection holds the schema definition for the
// AnnotationCollection entity: a named and colored group of the passages a
// User highlighted, across every Document, such as "Spelling mistakes" or "To
// review", after the W3C Web Annotation Data Model.
type AnnotationCollection struct {
	ent.Schema
}

// Mixin of the AnnotationCollection.
func (AnnotationCollection) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		MatchKeyMixin{Field: "name", MaxLen: 200},
	}
}

// Fields of the AnnotationCollection.
func (AnnotationCollection) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		field.String("name").
			MaxLen(100).
			NotEmpty(),
		// An sRGB color in CSS hexadecimal notation, in lowercase.
		field.String("color").
			MaxLen(7).
			Match(regexp.MustCompile(`^#[0-9a-f]{6}$`)),
	}
}

// Edges of the AnnotationCollection.
func (AnnotationCollection) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("annotation_collections").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
		// A highlight outlives its collection: the passage and the note are
		// worth keeping on their own.
		edge.To("annotations", Annotation.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

// Indexes of the AnnotationCollection.
func (AnnotationCollection) Indexes() []ent.Index {
	return []ent.Index{
		// The user picks a collection by its name, so two never share one.
		index.Fields("user_id", "name").Unique(),
	}
}
