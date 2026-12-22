package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"lum/internal/domain/catalog"
)

// AgentIdentifier holds the schema definition for the AgentIdentifier entity:
// an Agent's identifier in an authority (Wikidata, Open Library, VIAF, ISNI),
// which tells the agent apart from homonyms in every source that knows it.
type AgentIdentifier struct {
	ent.Schema
}

// Mixin of the AgentIdentifier.
func (AgentIdentifier) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the AgentIdentifier.
func (AgentIdentifier) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("agent_id", uuid.UUID{}),
		field.Enum("scheme").GoType(catalog.AgentIdentifierScheme("")),
		field.String("value").NotEmpty().MaxLen(100),
	}
}

// Edges of the AgentIdentifier.
func (AgentIdentifier) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).
			Ref("identifiers").
			Field("agent_id").
			Unique().
			Required(),
	}
}

// Indexes of the AgentIdentifier.
func (AgentIdentifier) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("agent_id", "scheme", "value").Unique(),
		index.Fields("scheme", "value"),
	}
}
