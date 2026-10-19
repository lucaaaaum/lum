package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// WorkContribution holds the schema definition for the WorkContribution entity.
// It links an Agent to a Work they created, along with the role they played.
type WorkContribution struct {
	ent.Schema
}

// Mixin of the WorkContribution.
func (WorkContribution) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the WorkContribution.
func (WorkContribution) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("agent_id", uuid.UUID{}),
		field.UUID("work_id", uuid.UUID{}),
		// Roles follow the MARC Code List for Relators (Library of Congress).
		// The MARC code is noted beside each value.
		field.Enum("role").Values(
			"author",       // aut
			"adapter",      // adp
			"illustrator",  // ill
			"artist",       // art
			"colorist",     // clr
			"photographer", // pht
			"cartographer", // ctg
			"interviewer",  // ivr
			"interviewee",  // ive
			"contributor",  // ctb
			"other",        // oth
		),
		// Free-text detail about the role, e.g. the actual role when it is "other".
		field.String("role_description").MaxLen(200).Default(""),
		// The name as printed in the resource, when it differs from the agent's
		// name: "J.R.R. Tolkien", "Bachman" (RDA statement of responsibility).
		field.String("credited_as").MaxLen(nameMaxLen).Optional(),
		// Order of this credit among the others: 1 for the first author, and so
		// on (ONIX SequenceNumber).
		field.Int("position").Positive().Optional(),
	}
}

// Edges of the WorkContribution.
func (WorkContribution) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).
			Ref("work_contributions").
			Field("agent_id").
			Unique().
			Required(),
		edge.From("work", Work.Type).
			Ref("contributions").
			Field("work_id").
			Unique().
			Required(),
	}
}

// Indexes of the WorkContribution.
func (WorkContribution) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("agent_id", "work_id", "role", "role_description").Unique(),
	}
}
