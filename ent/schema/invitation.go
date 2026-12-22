package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Invitation holds the schema definition for the Invitation entity: a link a
// user hands out so someone may create an account where the registration
// policy asks for one. Only the SHA-256 digest of the link's secret is kept,
// so the database alone never yields a working link.
type Invitation struct {
	ent.Schema
}

// Mixin of the Invitation.
func (Invitation) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the Invitation.
func (Invitation) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("creator_id", uuid.UUID{}).
			Immutable(),
		field.String("token_hash").
			NotEmpty().
			MaxLen(64).
			Unique().
			Immutable().
			Sensitive(),
		// A name only its creator and the administrator see, since the link
		// itself is shown once.
		field.String("label").
			NotEmpty().
			MaxLen(100).
			Optional().
			Nillable().
			Immutable(),
		field.Time("expires_at").
			Optional().
			Nillable().
			Immutable(),
		// How many people the link admits; NULL admits any number.
		field.Int("max_uses").
			Positive().
			Optional().
			Nillable().
			Immutable(),
		field.Int("use_count").
			NonNegative().
			Default(0),
		field.Time("revoked_at").
			Optional().
			Nillable(),
	}
}

// Edges of the Invitation.
func (Invitation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("creator", User.Type).
			Ref("invitations").
			Field("creator_id").
			Unique().
			Required().
			Immutable(),
		// The accounts created through the link outlive it.
		edge.To("users", User.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

// Indexes of the Invitation.
func (Invitation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("creator_id"),
	}
}

// Annotations of the Invitation.
func (Invitation) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"invitation_within_max_uses": "max_uses IS NULL OR use_count <= max_uses",
		}),
	}
}
