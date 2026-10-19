package schema

import (
	"bytes"
	"context"
	"errors"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	gen "lum/ent"
	"lum/ent/agentrelation"
	"lum/ent/hook"
)

// AgentRelation holds the schema definition for the AgentRelation entity.
// It states that the source agent has a relationship of the given type with
// the target agent. It is read as "<source> <type> <target>", e.g.
// "Ada Lovelace child_of Lord Byron" is stored as "Lord Byron parent_of Ada Lovelace".
type AgentRelation struct {
	ent.Schema
}

// Mixin of the AgentRelation.
func (AgentRelation) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		EDTFDateMixin{
			Name:    "begin_date",
			Comment: "When the relationship began, e.g. a marriage or the start of a membership.",
		},
		EDTFDateMixin{
			Name:    "end_date",
			Comment: "When the relationship ended.",
		},
	}
}

// Fields of the AgentRelation.
func (AgentRelation) Fields() []ent.Field {
	return []ent.Field{
		// Source, target and type are immutable: a relationship is a fact, so
		// correcting one means deleting it and creating another. This keeps the
		// consistency checks in Hooks to the create operation.
		field.UUID("source_id", uuid.UUID{}).Immutable(),
		field.UUID("target_id", uuid.UUID{}).Immutable(),
		// Bibliographic and institutional relationships follow the RDA Registry
		// agent elements (rdaregistry.info/Elements/a), whose ID is noted beside
		// each value. Kinship follows GEDCOM X (parent-child, couple) plus an
		// explicit sibling relationship (schema.org "sibling", Wikidata P3373),
		// since the shared parents are usually not cataloged.
		// Symmetric types (spouse_of, sibling_of, related_to) are stored once;
		// query both directions.
		field.Enum("type").Values(
			// RDA
			"alternate_identity_of",       // P50429 has real identity of person (source is the pseudonym)
			"hierarchical_subordinate_of", // P50008 has hierarchical superior
			"predecessor_of",              // P50423 has successor of collective agent
			"member_of",                   // P50444 / P50439 / P50441 is member of collective agent of
			"employee_of",                 // P50096 has employer
			"founder_of",                  // P51104 has founded corporate body of agent
			"related_to",                  // P50309 has related agent of agent
			// Kinship
			"parent_of",  // GEDCOM X ParentChild
			"spouse_of",  // GEDCOM X Couple
			"sibling_of", // schema.org sibling, Wikidata P3373
		).Immutable(),
		// Free-text detail, e.g. the kind of relationship when the type is "related_to".
		field.String("description").MaxLen(200).Default(""),
	}
}

// Edges of the AgentRelation.
func (AgentRelation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("source", Agent.Type).
			Ref("outgoing_relations").
			Field("source_id").
			Unique().
			Required().
			Immutable(),
		edge.From("target", Agent.Type).
			Ref("incoming_relations").
			Field("target_id").
			Unique().
			Required().
			Immutable(),
	}
}

// Indexes of the AgentRelation.
func (AgentRelation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("source_id", "target_id", "type", "description").Unique(),
	}
}

// Annotations of the AgentRelation.
func (AgentRelation) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			// No agent is related to itself.
			"agent_relation_not_self": "source_id <> target_id",
			// Symmetric relationships are stored once, in a canonical order, so the
			// unique index also rejects the reverse duplicate ("B sibling_of A").
			"agent_relation_symmetric_order": "type NOT IN ('spouse_of', 'sibling_of', 'related_to') OR source_id < target_id",
		}),
	}
}

var (
	// ErrSelfRelation is returned when an agent would be related to itself.
	ErrSelfRelation = errors.New("an agent cannot be related to itself")
	// ErrReverseRelation is returned when the same relationship already exists
	// in the opposite direction ("A parent_of B" when "B parent_of A" exists).
	ErrReverseRelation = errors.New("the same relationship already exists in the opposite direction")
)

// isSymmetric reports whether a relationship type reads the same both ways.
func isSymmetric(t agentrelation.Type) bool {
	switch t {
	case agentrelation.TypeSpouseOf, agentrelation.TypeSiblingOf, agentrelation.TypeRelatedTo:
		return true
	}
	return false
}

// Hooks of the AgentRelation.
func (AgentRelation) Hooks() []ent.Hook {
	return []ent.Hook{
		hook.On(func(next ent.Mutator) ent.Mutator {
			return hook.AgentRelationFunc(func(ctx context.Context, m *gen.AgentRelationMutation) (gen.Value, error) {
				src, srcOK := m.SourceID()
				dst, dstOK := m.TargetID()
				typ, typOK := m.GetType()
				if !srcOK || !dstOK || !typOK {
					// Missing required values are reported by Ent's own validation.
					return next.Mutate(ctx, m)
				}
				if src == dst {
					return nil, ErrSelfRelation
				}
				if isSymmetric(typ) {
					// Store symmetric relationships in canonical order; the CHECK
					// constraint and the unique index do the rest.
					if bytes.Compare(src[:], dst[:]) > 0 {
						m.SetSourceID(dst)
						m.SetTargetID(src)
					}
					return next.Mutate(ctx, m)
				}
				exists, err := m.Client().AgentRelation.Query().
					Where(
						agentrelation.SourceID(dst),
						agentrelation.TargetID(src),
						agentrelation.TypeEQ(typ),
					).
					Exist(ctx)
				if err != nil {
					return nil, err
				}
				if exists {
					return nil, ErrReverseRelation
				}
				return next.Mutate(ctx, m)
			})
		}, ent.OpCreate),
	}
}
