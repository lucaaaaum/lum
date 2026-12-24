package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"

	"lum/internal/domain/display"
	"lum/internal/domain/keyboard"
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
		// Whether the others who see a new Document may identify it.
		field.Bool("default_document_others_may_identify").Default(false),
		// Whether other users see the account; it applies only when the
		// instance lets users choose (LUM_USER_VISIBILITY=user_choice).
		field.Enum("profile_visibility").
			GoType(sharing.Visibility("")).
			Default(string(sharing.Private)),
		// Visibility a new Reading gets; it applies only when the instance
		// lets users choose (LUM_READING_VISIBILITY=user_choice).
		field.Enum("default_reading_visibility").
			GoType(sharing.Visibility("")).
			Default(string(sharing.Private)),
		// Visibility a new highlight gets; it applies only when the instance
		// lets users choose (LUM_ANNOTATION_VISIBILITY=user_choice).
		field.Enum("default_annotation_visibility").
			GoType(sharing.Visibility("")).
			Default(string(sharing.Private)),
		// Visibility a new Shelf gets when its creation does not choose one.
		field.Enum("default_shelf_visibility").
			GoType(sharing.Visibility("")).
			Default(string(sharing.Private)),
		// Whether opening an abandoned Document marks it as being read again.
		field.Bool("resume_abandoned_readings").Default(true),
		// Whether a highlight group created while reading belongs to that
		// Document alone unless the user says otherwise.
		field.Bool("new_collections_of_book").Default(false),
		// How many pages the reader fetches beyond the one shown, as the user
		// chose it; the reader fetches no more than the instance allows, and
		// NULL takes the instance limit.
		field.Int("reader_fetch_ahead").
			NonNegative().
			Optional().
			Nillable(),
		field.Int("reader_fetch_behind").
			NonNegative().
			Optional().
			Nillable(),
		// Whether shortcuts of a single character (a letter, a digit or a
		// punctuation mark, with no modifier) work, as WCAG 2.1.4 asks a user
		// to be able to turn them off.
		field.Bool("single_key_shortcuts").Default(true),
		// The keys the user chose for the interface's actions, in place of
		// its defaults; an action left out keeps its default.
		field.JSON("shortcut_keys", keyboard.Keys{}).Optional(),
		// How much the interface moves: as the device says, reduced or full.
		field.Enum("motion").
			GoType(display.Motion("")).
			Default(string(display.MotionSystem)),
		// The look of the interface, which never changes its layout.
		field.Enum("theme").
			GoType(display.Theme("")).
			Default(string(display.ThemePaper)),
		// Whether the interface is light or dark, following the device by default.
		field.Enum("color_scheme").
			GoType(display.ColorScheme("")).
			Default(string(display.ColorSchemeSystem)),
		// The angle the books on a shelf are seen from.
		field.Enum("book_view").
			GoType(display.BookView("")).
			Default(string(display.BookViewFront)),
		// The language the interface speaks to the user, as a BCP 47 tag;
		// NULL leaves it to each device.
		field.String("interface_language").
			MaxLen(languageTagMaxLen).
			Validate(validateLanguageTag).
			Optional().
			Nillable(),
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
