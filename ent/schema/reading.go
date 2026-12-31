package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"lum/internal/domain/reading"
	"lum/internal/domain/sharing"
)

// Reading holds the schema definition for the Reading entity: what a User
// keeps of reading a Document, where they stopped, how far they are, their
// status and their rating. It belongs to the Document rather than to the
// device, so a book opens where it was left on any of them.
type Reading struct {
	ent.Schema
}

// Mixin of the Reading.
func (Reading) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the Reading.
func (Reading) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		field.UUID("document_id", uuid.UUID{}).Immutable(),
		field.Enum("status").
			GoType(reading.Status("")).
			Optional().
			Nillable(),
		// In half stars, so 1 is half a star and 10 is five.
		field.Int("rating").
			Range(1, reading.MaxRating).
			Optional().
			Nillable(),
		// Whether the users who see the Document see this reading's status,
		// rating and progress; it applies only when the instance lets users
		// choose (LUM_READING_VISIBILITY=user_choice).
		field.Enum("visibility").
			GoType(sharing.Visibility("")).
			Default(string(sharing.Private)),
		// The position follows Readium's Locator: the unit of the
		// publication, an EPUB CFI and a passage of its text, which find the
		// place again on a screen that breaks pages elsewhere, and the
		// fraction of the unit, for when the book changed under them.
		field.String("unit_id").
			MaxLen(1000).
			Optional().
			Nillable(),
		field.String("cfi").
			MaxLen(4000).
			Optional().
			Nillable(),
		field.String("text").
			MaxLen(1000).
			Optional().
			Nillable(),
		field.Float("progression").
			Range(0, 1).
			Optional().
			Nillable(),
		// How much of the whole book has been read, through the end of what
		// the reader showed.
		field.Float("total_progression").
			Range(0, 1).
			Optional().
			Nillable(),
		field.Time("last_read_at").
			Optional().
			Nillable(),
	}
}

// Edges of the Reading.
func (Reading) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("readings").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
		edge.From("document", Document.Type).
			Ref("readings").
			Field("document_id").
			Unique().
			Required().
			Immutable(),
		edge.To("read_throughs", ReadThrough.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("page_visits", PageVisit.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes of the Reading.
func (Reading) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "document_id").Unique(),
		index.Fields("document_id"),
	}
}
