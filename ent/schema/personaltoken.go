package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// PersonalToken holds the schema definition for the PersonalToken entity: a
// secret a user gives a program, such as an AI assistant, so it acts for them
// without their password. Only the SHA-256 digest of the secret is kept, so
// the database alone never yields a working token.
type PersonalToken struct {
	ent.Schema
}

// Mixin of the PersonalToken.
func (PersonalToken) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the PersonalToken.
func (PersonalToken) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).
			Immutable(),
		field.String("token_hash").
			NotEmpty().
			MaxLen(64).
			Unique().
			Immutable().
			Sensitive(),
		field.String("label").
			NotEmpty().
			MaxLen(100).
			Immutable(),
		field.Time("expires_at").
			Optional().
			Nillable().
			Immutable(),
		field.Time("last_used_at").
			Optional().
			Nillable(),
	}
}

// Edges of the PersonalToken.
func (PersonalToken) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("personal_tokens").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
	}
}

// Indexes of the PersonalToken.
func (PersonalToken) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id"),
	}
}
