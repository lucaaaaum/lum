package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"

	"lum/internal/domain/auth"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

// SystemSettings holds the schema definition for the SystemSettings entity:
// the settings the administrator changed through the API, in a single row.
// A field left unset keeps the value of the configuration file, the
// environment or the default, and a value the file or the environment sets
// wins over the one saved here.
type SystemSettings struct {
	ent.Schema
}

// Mixin of the SystemSettings.
func (SystemSettings) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the SystemSettings.
func (SystemSettings) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("registration").
			GoType(auth.Registration("")).
			Optional().
			Nillable(),
		field.Enum("user_visibility").
			GoType(auth.UserVisibility("")).
			Optional().
			Nillable(),
		field.Enum("document_download").
			GoType(sharing.DownloadPolicy("")).
			Optional().
			Nillable(),
		field.Enum("library_layout").
			GoType(documents.LibraryLayout("")).
			Optional().
			Nillable(),
		field.String("library_template").
			MaxLen(1000).
			Validate(validatePathTemplate).
			Optional().
			Nillable(),
		// The external catalogs to ask, in order of preference; an empty list
		// turns lookups off, while NULL leaves the choice to the
		// configuration.
		field.JSON("metadata_sources", []documents.MetadataSourceName{}).
			Optional(),
	}
}

func validatePathTemplate(source string) error {
	_, err := documents.ParsePathTemplate(source)
	return err
}
