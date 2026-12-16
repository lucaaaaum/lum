package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// AgentName holds the schema definition for the AgentName entity.
// It records a variant name of an Agent (RDA "variant name of agent";
// MARC 4XX): other spellings, transliterations, translations, names used at
// other times. Pseudonyms are not variant names but separate Agents linked
// through AgentRelation (alternate_identity_of).
type AgentName struct {
	ent.Schema
}

// Mixin of the AgentName.
func (AgentName) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		MatchKeyMixin{Field: "name", MaxLen: 2 * nameMaxLen},
	}
}

// Fields of the AgentName.
func (AgentName) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("agent_id", uuid.UUID{}),
		field.String("name").NotEmpty().MaxLen(nameMaxLen),
		field.String("sort_name").MaxLen(nameMaxLen).Optional(),
		// Language and script of the name, e.g. "ru" for "Лев Толстой" and
		// "ru-Latn" for its transliteration "Lev Tolstoy".
		field.String("language").
			MaxLen(languageTagMaxLen).
			Validate(validateLanguageTag).
			Optional(),
	}
}

// Edges of the AgentName.
func (AgentName) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).
			Ref("variant_names").
			Field("agent_id").
			Unique().
			Required(),
	}
}

// Indexes of the AgentName.
func (AgentName) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("agent_id", "name").Unique(),
		index.Fields("name"),
	}
}
