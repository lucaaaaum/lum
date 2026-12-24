package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"

	"lum/internal/domain/sharing"
)

// Document holds the schema definition for the Document entity.
type Document struct {
	ent.Schema
}

// Mixin of the Document.
func (Document) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the Document.
func (Document) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("file_id", uuid.UUID{}),
		field.UUID("manifestation_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("owner_id", uuid.UUID{}).Optional().Nillable(),
		// What whoever keeps the Document says of this copy, such as a missing
		// page; what the book is about belongs to the Manifestation and the Work.
		field.String("owner_note").MaxLen(4000).Optional(),
		field.String("original_filename").MaxLen(255).Optional().Immutable(),
		// Who besides the owner sees the Document. A Document without an
		// owner is seen by no one, whatever its visibility.
		field.Enum("visibility").
			GoType(sharing.Visibility("")).
			Default(string(sharing.Private)),
		// Whether those who see the Document may download its whole file;
		// it applies only when the instance leaves the choice to owners
		// (LUM_DOCUMENT_DOWNLOAD=owner_choice).
		field.Bool("downloadable").Default(true),
		// Whether the others who see the Document may tell lum which
		// publication it is; it applies only when the instance leaves the
		// choice to owners (LUM_DOCUMENT_IDENTIFICATION=owner_choice).
		field.Bool("others_may_identify").Default(false),
	}
}

// Edges of the Document.
func (Document) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("file", File.Type).Ref("documents").Field("file_id").Unique().Required(),
		edge.From("manifestation", Manifestation.Type).Ref("documents").Field("manifestation_id").Unique(),
		edge.From("owner", User.Type).Ref("documents").Field("owner_id").Unique(),
		edge.To("readings", Reading.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// Annotations outlive the Document: removing it first moves them to a
		// RemovedDocument, and the database refuses to delete it otherwise.
		edge.To("annotations", Annotation.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
		// So do the collections that belong to it alone.
		edge.To("annotation_collections", AnnotationCollection.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("shelf_entries", ShelfEntry.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}
