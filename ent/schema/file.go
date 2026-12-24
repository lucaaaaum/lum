package schema

import (
	"fmt"
	"io/fs"
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// File holds the schema definition for the File entity. It is the stored
// content: identical uploads share one File, found by its SHA-256 digest,
// while path is the human-readable location derived from the catalog.
type File struct {
	ent.Schema
}

// Mixin of the File.
func (File) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the File.
func (File) Fields() []ent.Field {
	return []ent.Field{
		field.String("path").
			MaxLen(4096).
			Unique().
			Validate(validateStoragePath),
		field.String("sha256").
			MaxLen(64).
			Match(regexp.MustCompile(`^[0-9a-f]{64}$`)).
			Unique().
			Immutable(),
		field.Int64("size").NonNegative().Immutable(),
		// RFC 6838 caps type and subtype at 127 characters each.
		field.String("media_type").NotEmpty().MaxLen(255),
		// How many pages the content would have in print; NULL until they are
		// counted, and zero when the file does not let them be.
		field.Int("pages").NonNegative().Optional().Nillable(),
	}
}

// validateStoragePath requires slash-separated paths relative to the storage
// root, so the same row works on local disk and on object storage.
func validateStoragePath(p string) error {
	if !fs.ValidPath(p) || p == "." {
		return fmt.Errorf("storage path %q must be relative, slash-separated and without . or .. elements", p)
	}
	return nil
}

// Edges of the File.
func (File) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("documents", Document.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}
