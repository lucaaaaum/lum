package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// PageVisit holds the schema definition for the PageVisit entity: a while a
// User spent on one page of a Document, as KOReader's statistics keep it per
// page, so the book's map shows what was read and how long each page took.
// Pages are those the publication would have in print, numbered from 0 in
// reading order, so a visit falls on the same page whatever the screen.
type PageVisit struct {
	ent.Schema
}

// Mixin of the PageVisit.
func (PageVisit) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the PageVisit.
func (PageVisit) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("reading_id", uuid.UUID{}).Immutable(),
		field.Int("page").NonNegative().Immutable(),
		field.Time("started_at").Immutable(),
		field.Int("seconds").Positive().Immutable(),
	}
}

// Edges of the PageVisit.
func (PageVisit) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("reading", Reading.Type).
			Ref("page_visits").
			Field("reading_id").
			Unique().
			Required().
			Immutable(),
	}
}

// Indexes of the PageVisit.
func (PageVisit) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("reading_id", "page"),
	}
}
