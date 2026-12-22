package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// AgentPortrait holds the schema definition for the AgentPortrait entity: the
// image of an AgentProfile, kept by lum rather than linked to its source, so
// showing it tells no one who reads what. Its bytes live in the database,
// apart from the profile, since a thumbnail is small and has no file of its
// own to arrange.
type AgentPortrait struct {
	ent.Schema
}

// Mixin of the AgentPortrait.
func (AgentPortrait) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}, CreditMixin{}}
}

// Fields of the AgentPortrait.
func (AgentPortrait) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("profile_id", uuid.UUID{}).Unique(),
		// IANA media type of the image: JPEG, PNG, WebP or GIF.
		field.String("media_type").NotEmpty().MaxLen(100),
		field.Bytes("content").NotEmpty().MaxLen(4 << 20),
		// Hex SHA-256 of the content, the strong ETag it is sent with.
		field.String("sha256").MaxLen(64),
		field.Int("width").NonNegative(),
		field.Int("height").NonNegative(),
	}
}

// Edges of the AgentPortrait.
func (AgentPortrait) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("profile", AgentProfile.Type).
			Ref("portrait").
			Field("profile_id").
			Unique().
			Required(),
	}
}
