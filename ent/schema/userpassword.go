package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// UserPassword holds the schema definition for the UserPassword entity: the
// local password credential of a User. It lives apart from User so the hash is
// never loaded with the account, and so other credentials (OpenID Connect,
// passkeys) can be added as sibling entities. updated_at records the last
// password change.
type UserPassword struct {
	ent.Schema
}

// Mixin of the UserPassword.
func (UserPassword) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the UserPassword.
func (UserPassword) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		// Argon2id hash (RFC 9106) in PHC string format. Never store or log
		// the plain password.
		field.String("hash").NotEmpty().MaxLen(255).Sensitive(),
	}
}

// Edges of the UserPassword.
func (UserPassword) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("password").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
	}
}
