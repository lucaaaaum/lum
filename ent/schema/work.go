package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"lum/internal/domain/documents"
)

// Work holds the schema definition for the Work entity.
// A Work is the abstract intellectual creation (FRBR), realized through Expressions.
type Work struct {
	ent.Schema
}

// Mixin of the Work.
func (Work) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		EDTFDateMixin{
			Name:    "origin_date",
			Comment: "Date the work was created or first published.",
		},
		MatchKeyMixin{Field: "title", MaxLen: 2 * titleMaxLen},
		SortKeyMixin{Preferred: "sort_title", Fallback: "title", MaxLen: 2 * titleMaxLen},
	}
}

// Fields of the Work.
func (Work) Fields() []ent.Field {
	return []ent.Field{
		// Preferred title of the work (RDA; MARC 130/240), usually the original title.
		field.String("title").NotEmpty().MaxLen(titleMaxLen),
		// Title used for alphabetical sorting, without leading articles
		// ("Hobbit, The"); the role of MARC nonfiling characters. Falls back to title.
		field.String("sort_title").MaxLen(titleMaxLen).Optional(),
		field.String("description").MaxLen(4000).Optional(),
		// Where the description came from; unset when lum did not record it.
		field.String("description_source").GoType(documents.DescriptionSource("")).Optional(),
		field.String("origin_country_id").MaxLen(2).Optional().Nillable(),
		field.String("original_language").
			MaxLen(languageTagMaxLen).
			Validate(validateLanguageTag).
			Optional(),
	}
}

// Edges of the Work.
func (Work) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("contributions", WorkContribution.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("expressions", Expression.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.From("origin_country", Country.Type).Ref("origin_works").Field("origin_country_id").Unique(),
	}
}
