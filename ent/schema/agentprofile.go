package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
	"github.com/google/uuid"
)

// AgentProfile holds the schema definition for the AgentProfile entity.
// It is what external sources know of an Agent (a portrait, biographies,
// quotes), kept so a profile never waits on the network, apart from what the
// catalog itself records, which a person or a file set. An Agent has one,
// written by the last lookup, even when no source knew them. The identifiers
// the sources found are the Agent's own (AgentIdentifier).
type AgentProfile struct {
	ent.Schema
}

// Mixin of the AgentProfile.
func (AgentProfile) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the AgentProfile.
func (AgentProfile) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("agent_id", uuid.UUID{}).Unique(),
		// Whether any source knew the agent.
		field.Bool("found").Default(false),
		field.Time("looked_up_at").Default(nowUTC),
	}
}

// Edges of the AgentProfile.
func (AgentProfile) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).
			Ref("profile").
			Field("agent_id").
			Unique().
			Required(),
		edge.To("texts", AgentProfileText.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("portrait", AgentPortrait.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// urlMaxLen bounds addresses; browsers handle far longer ones, but no page
// lum links to needs more.
const urlMaxLen = 2048

// CreditMixin adds what reusing a work under a license asks to be shown with
// it: who made it, the license, and where it came from.
type CreditMixin struct {
	mixin.Schema
}

// Fields of the CreditMixin.
func (CreditMixin) Fields() []ent.Field {
	return []ent.Field{
		field.String("creator").MaxLen(nameMaxLen).Optional(),
		field.String("license").MaxLen(200).Optional(),
		field.String("license_url").MaxLen(urlMaxLen).Optional(),
		field.String("source_url").MaxLen(urlMaxLen).Optional(),
		field.String("source_name").MaxLen(200).Optional(),
	}
}
