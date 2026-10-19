package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// ExpressionContribution holds the schema definition for the ExpressionContribution entity.
// It links an Agent to an Expression they realized (a translation, an abridgement, a narration…), along with the role they played.
type ExpressionContribution struct {
	ent.Schema
}

// Mixin of the ExpressionContribution.
func (ExpressionContribution) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the ExpressionContribution.
func (ExpressionContribution) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("agent_id", uuid.UUID{}),
		field.UUID("expression_id", uuid.UUID{}),
		// Roles follow the MARC Code List for Relators (Library of Congress).
		// The MARC code is noted beside each value.
		field.Enum("role").Values(
			"translator",                   // trl
			"editor",                       // edt
			"abridger",                     // abr
			"annotator",                    // ann
			"commentator_for_written_text", // cwt
			"narrator",                     // nrt
			"contributor",                  // ctb
			"other",                        // oth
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

// Edges of the ExpressionContribution.
func (ExpressionContribution) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).
			Ref("expression_contributions").
			Field("agent_id").
			Unique().
			Required(),
		edge.From("expression", Expression.Type).
			Ref("contributions").
			Field("expression_id").
			Unique().
			Required(),
	}
}

// Indexes of the ExpressionContribution.
func (ExpressionContribution) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("agent_id", "expression_id", "role", "role_description").Unique(),
	}
}
