package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"

	"lum/internal/domain/sharing"
)

// UserSettings holds the schema definition for the UserSettings entity: the
// preferences of a User, kept apart from the account so new ones never touch
// it. A user without a row has every default.
type UserSettings struct {
	ent.Schema
}

// Mixin of the UserSettings.
func (UserSettings) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the UserSettings.
func (UserSettings) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Unique().Immutable(),
		// Visibility a new Document gets when its upload does not choose one.
		field.Enum("default_document_visibility").
			GoType(sharing.Visibility("")).
			Default(string(sharing.Private)),
		// Whether a new Document may be downloaded whole by those who see it.
		field.Bool("default_document_downloadable").Default(true),
		// Whether other users see the account; it applies only when the
		// instance lets users choose (LUM_USER_VISIBILITY=user_choice).
		field.Enum("profile_visibility").
			GoType(sharing.Visibility("")).
			Default(string(sharing.Private)),
	}
}

// Edges of the UserSettings.
func (UserSettings) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("settings").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
	}
}
