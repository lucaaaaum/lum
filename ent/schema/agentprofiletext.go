package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"lum/internal/domain/catalog"
)

// AgentProfileText holds the schema definition for the AgentProfileText
// entity: a biography or a quote of an AgentProfile, in one language.
type AgentProfileText struct {
	ent.Schema
}

// Mixin of the AgentProfileText.
func (AgentProfileText) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}, CreditMixin{}}
}

// Fields of the AgentProfileText.
func (AgentProfileText) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("profile_id", uuid.UUID{}),
		field.Enum("kind").GoType(catalog.ProfileTextKind("")),
		field.String("language").
			MaxLen(languageTagMaxLen).
			Validate(validateLanguageTag),
		field.String("text").NotEmpty().MaxLen(8000),
	}
}

// Edges of the AgentProfileText.
func (AgentProfileText) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("profile", AgentProfile.Type).
			Ref("texts").
			Field("profile_id").
			Unique().
			Required(),
	}
}

// Indexes of the AgentProfileText.
func (AgentProfileText) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("profile_id", "kind", "language").Unique(),
	}
}
