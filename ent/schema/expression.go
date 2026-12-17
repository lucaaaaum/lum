package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Expression holds the schema definition for the Expression entity.
// An Expression is a specific realization of a Work (FRBR): the original text,
// a translation, an abridgement, an audiobook narration… One Expression can be
// published in many Manifestations, and one Manifestation can embody several
// Expressions (omnibus editions).
type Expression struct {
	ent.Schema
}

// Mixin of the Expression.
func (Expression) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		EDTFDateMixin{
			Name:    "date",
			Comment: "Date the expression was created, e.g. the year of a translation.",
		},
		MatchKeyMixin{Field: "title", MaxLen: 2 * titleMaxLen},
	}
}

// Fields of the Expression.
func (Expression) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("work_id", uuid.UUID{}),
		// Title of this expression when it differs from the work's (e.g. a translated title).
		field.String("title").MaxLen(titleMaxLen).Optional(),
		field.String("sort_title").MaxLen(titleMaxLen).Optional(),
		field.String("language").
			MaxLen(languageTagMaxLen).
			Validate(validateLanguageTag).
			Default("und"),
	}
}

// Edges of the Expression.
func (Expression) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("work", Work.Type).
			Ref("expressions").
			Field("work_id").
			Unique().
			Required(),
		edge.To("contributions", ExpressionContribution.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("manifestations", Manifestation.Type),
	}
}
