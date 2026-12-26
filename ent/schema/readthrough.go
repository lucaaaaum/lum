package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"lum/internal/domain/reading"
)

// ReadThrough holds the schema definition for the ReadThrough entity: one time
// a User read a Document, from the day they started to the day they finished,
// as schema.org's ReadAction does with startTime and endTime. A book read
// again has one for each time.
type ReadThrough struct {
	ent.Schema
}

// Mixin of the ReadThrough.
func (ReadThrough) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the ReadThrough.
func (ReadThrough) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("reading_id", uuid.UUID{}).Immutable(),
		// Days where the user reads rather than instants, so no time zone
		// shifts them. Empty when the user never told lum of that end.
		field.String("started_on").
			GoType(reading.Day("")).
			MaxLen(reading.DayLen).
			Validate(reading.ValidateDay).
			Optional().
			Nillable(),
		field.String("finished_on").
			GoType(reading.Day("")).
			MaxLen(reading.DayLen).
			Validate(reading.ValidateDay).
			Optional().
			Nillable(),
	}
}

// Edges of the ReadThrough.
func (ReadThrough) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("reading", Reading.Type).
			Ref("read_throughs").
			Field("reading_id").
			Unique().
			Required().
			Immutable(),
	}
}

// Indexes of the ReadThrough.
func (ReadThrough) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("reading_id"),
	}
}
