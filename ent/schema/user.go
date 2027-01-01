package schema

import (
	"context"
	"fmt"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
	"golang.org/x/text/secure/precis"

	gen "lum/ent"
	"lum/ent/hook"
	"lum/internal/domain/auth"
)

// User holds the schema definition for the User entity: an account of the
// service. Preferences (locale, theme…) belong to the user's settings, not here.
type User struct {
	ent.Schema
}

// Mixin of the User.
func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		// Login name, normalized by a hook with the PRECIS UsernameCaseMapped
		// profile (RFC 8265): Unicode NFC, width mapping and case folding, so
		// "Machado" and "machado" are the same account.
		field.String("username").NotEmpty().MaxLen(100).Unique(),
		// The person's real name, as a single free-form field in natural order
		// (W3C "Personal names around the world": no given/family split, which
		// many cultures don't fit). Normalized by a hook with the PRECIS
		// Nickname profile (RFC 8266), which trims and collapses spaces.
		field.String("name").NotEmpty().MaxLen(nameMaxLen).Optional(),
		field.String("bio").NotEmpty().MaxLen(500).Optional(),
		// The first account of an instance is its administrator.
		field.Enum("role").
			GoType(auth.Role("")).
			Default(string(auth.RoleMember)),
		// The invitation the account was created through, if any.
		field.UUID("invitation_id", uuid.UUID{}).
			Optional().
			Nillable().
			Immutable(),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		// Documents outlive their owner for now. Whether deleting a user also
		// deletes their documents is still open (instance or per-document
		// setting).
		edge.To("documents", Document.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("password", UserPassword.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("settings", UserSettings.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("reader_profiles", ReaderProfile.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("readings", Reading.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("annotations", Annotation.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("annotation_collections", AnnotationCollection.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("shelves", Shelf.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("invitations", Invitation.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("personal_tokens", PersonalToken.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.From("invitation", Invitation.Type).
			Ref("users").
			Field("invitation_id").
			Unique().
			Immutable(),
	}
}

// Indexes of the User.
func (User) Indexes() []ent.Index {
	return []ent.Index{
		// Deleting an invitation, as deleting its creator does, clears it on
		// every account created through it.
		index.Fields("invitation_id"),
	}
}

// Hooks of the User.
func (User) Hooks() []ent.Hook {
	return []ent.Hook{
		// Normalize identifiers before saving, so the unique index compares
		// usernames the way people read them.
		hook.On(func(next ent.Mutator) ent.Mutator {
			return hook.UserFunc(func(ctx context.Context, m *gen.UserMutation) (gen.Value, error) {
				if v, ok := m.Username(); ok {
					normalized, err := precis.UsernameCaseMapped.String(v)
					if err != nil {
						return nil, fmt.Errorf("invalid username %q: %w", v, err)
					}
					m.SetUsername(normalized)
				}
				if v, ok := m.Name(); ok {
					normalized, err := precis.Nickname.String(v)
					if err != nil {
						return nil, fmt.Errorf("invalid name %q: %w", v, err)
					}
					m.SetName(normalized)
				}
				return next.Mutate(ctx, m)
			})
		}, ent.OpCreate|ent.OpUpdate|ent.OpUpdateOne),
	}
}
