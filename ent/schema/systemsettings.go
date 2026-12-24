package schema

import (
	"errors"
	"strings"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"

	"lum/internal/domain/auth"
	"lum/internal/domain/catalog"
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
		field.String("instance_name").
			MaxLen(100).
			Validate(validateInstanceName).
			Optional().
			Nillable(),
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
		field.Enum("document_identification").
			GoType(sharing.IdentificationPolicy("")).
			Optional().
			Nillable(),
		field.Enum("reading_visibility").
			GoType(sharing.ReadingVisibility("")).
			Optional().
			Nillable(),
		field.Enum("annotation_visibility").
			GoType(sharing.AnnotationVisibility("")).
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
		// The sources of agents' profiles, in order of preference; an empty
		// list turns their lookups off, while NULL leaves the choice to the
		// configuration.
		field.JSON("agent_sources", []catalog.AgentSourceName{}).
			Optional(),
		// How many pages the reader may fetch beyond the one shown; each user
		// may fetch less.
		field.Int("reader_fetch_ahead").
			NonNegative().
			Optional().
			Nillable(),
		field.Int("reader_fetch_behind").
			NonNegative().
			Optional().
			Nillable(),
	}
}

func validateInstanceName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("the instance name is blank")
	}
	return nil
}

func validatePathTemplate(source string) error {
	_, err := documents.ParsePathTemplate(source)
	return err
}
