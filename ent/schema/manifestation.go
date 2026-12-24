package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"lum/internal/domain/documents"
)

// Manifestation holds the schema definition for the Manifestation entity.
// A Manifestation is a concrete publication (FRBR): an edition with its
// publishers, date, format and identifiers such as the ISBN.
type Manifestation struct {
	ent.Schema
}

// Mixin of the Manifestation.
func (Manifestation) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		EDTFDateMixin{
			Name:    "publication_date",
			Comment: "Date of publication of this edition.",
		},
		MatchKeyMixin{Field: "title", MaxLen: 2 * titleMaxLen},
		SortKeyMixin{Preferred: "sort_title", Fallback: "title", MaxLen: 2 * titleMaxLen},
	}
}

// Fields of the Manifestation.
func (Manifestation) Fields() []ent.Field {
	return []ent.Field{
		// Title elements as they appear on the title page (RDA; MARC 245).
		// Title proper (245 $a).
		field.String("title").NotEmpty().MaxLen(titleMaxLen),
		// Other title information, i.e. the subtitle (245 $b).
		field.String("subtitle").MaxLen(titleMaxLen).Optional(),
		// Number of a part or volume, e.g. "Volume 2" (245 $n).
		field.String("part_number").MaxLen(100).Optional(),
		// Name of a part or volume, e.g. "The Two Towers" (245 $p).
		field.String("part_name").MaxLen(titleMaxLen).Optional(),
		// Title used for alphabetical sorting, without leading articles. Falls back to title.
		field.String("sort_title").MaxLen(titleMaxLen).Optional(),
		// Edition statement as printed, e.g. "2nd revised edition" (RDA; MARC 250).
		field.String("edition_statement").MaxLen(500).Optional(),
		field.String("description").MaxLen(4000).Optional(),
		// Where the description came from; unset when lum did not record it.
		field.String("description_source").GoType(documents.DescriptionSource("")).Optional(),
		field.String("format").MaxLen(100).Optional(),
		// How the edition can be read, as its file says (EPUB Accessibility
		// 1.1), in the schema.org vocabularies' own terms.
		field.JSON("accessibility", documents.Accessibility{}).Optional(),
		// What documents are filtered by, read from accessibility when it is
		// set: whether text alone carries the whole edition, whether it can be
		// listened to as a recording, and whether it declares no hazard.
		field.Bool("readable_without_sight").Default(false),
		field.Bool("prerecorded_audio").Default(false),
		field.Bool("hazard_free").Default(false),
	}
}

// Edges of the Manifestation.
func (Manifestation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("expressions", Expression.Type).Ref("manifestations"),
		edge.To("contributions", ManifestationContribution.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("identifiers", ManifestationIdentifier.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// Files outlive the catalog record: deleting a manifestation unlinks them.
		edge.To("documents", Document.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}
