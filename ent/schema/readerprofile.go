package schema

import (
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"lum/internal/domain/reader"
)

// hexadecimalColor is an sRGB color in CSS hexadecimal notation, in lowercase.
var hexadecimalColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// ReaderProfile holds the schema definition for the ReaderProfile entity: a
// named set of reader settings a user picks on each device, such as one for a
// phone and one for a large monitor. It keeps only the settings it changes;
// a NULL takes the System Default (reader.SystemDefault), or, for how far the
// reader fetches, the user's own setting.
type ReaderProfile struct {
	ent.Schema
}

// Mixin of the ReaderProfile.
func (ReaderProfile) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the ReaderProfile.
func (ReaderProfile) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		field.String("name").
			MaxLen(100).
			NotEmpty(),
		field.Enum("flow").
			GoType(reader.Flow("")).
			Optional().
			Nillable(),
		field.Enum("wheel_paging").
			GoType(reader.WheelPaging("")).
			Optional().
			Nillable(),
		field.Int("column_count").
			Range(1, reader.MaxColumnCount).
			Optional().
			Nillable(),
		// A percentage of the System Default's size.
		field.Int("font_size").
			Positive().
			Optional().
			Nillable(),
		// A multiple of the font size, as a unitless CSS line-height; below 1
		// the lines overlap.
		field.Float("line_height").
			Min(1).
			Optional().
			Nillable(),
		field.Enum("typeface").
			GoType(reader.Typeface("")).
			Optional().
			Nillable(),
		field.Int("line_length").
			Positive().
			Optional().
			Nillable(),
		field.Float("letter_spacing").
			Min(0).
			Optional().
			Nillable(),
		field.Float("word_spacing").
			Min(0).
			Optional().
			Nillable(),
		field.Float("paragraph_spacing").
			Min(0).
			Optional().
			Nillable(),
		field.Int("margin_inline").
			NonNegative().
			Optional().
			Nillable(),
		field.Int("margin_block").
			NonNegative().
			Optional().
			Nillable(),
		field.Enum("text_align").
			GoType(reader.TextAlign("")).
			Optional().
			Nillable(),
		field.Bool("hyphenation").
			Optional().
			Nillable(),
		field.Enum("palette").
			GoType(reader.Palette("")).
			Optional().
			Nillable(),
		field.String("text_color").
			MaxLen(7).
			Match(hexadecimalColor).
			Optional().
			Nillable(),
		field.String("background_color").
			MaxLen(7).
			Match(hexadecimalColor).
			Optional().
			Nillable(),
		field.Int("fetch_ahead").
			NonNegative().
			Optional().
			Nillable(),
		field.Int("fetch_behind").
			NonNegative().
			Optional().
			Nillable(),
		field.Bool("note_popups").Optional().Nillable(),
		field.Bool("link_popups").Optional().Nillable(),
		field.Bool("external_link_popups").Optional().Nillable(),
		field.Bool("announce_pages").Optional().Nillable(),
		field.Bool("hide_interface").Optional().Nillable(),
	}
}

// Edges of the ReaderProfile.
func (ReaderProfile) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("reader_profiles").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
	}
}

// Indexes of the ReaderProfile.
func (ReaderProfile) Indexes() []ent.Index {
	return []ent.Index{
		// A device asks which profile to use by name, so two of one user's
		// profiles never share one.
		index.Fields("user_id", "name").Unique(),
	}
}
