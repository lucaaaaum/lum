package schema

import (
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// AnnotationCollection holds the schema definition for the
// AnnotationCollection entity: a named and colored group of the passages a
// User highlighted, such as "Spelling mistakes" or "To review", after the W3C
// Web Annotation Data Model. It spans every Document, or belongs to one alone,
// such as "Characters" in a novel.
type AnnotationCollection struct {
	ent.Schema
}

// Mixin of the AnnotationCollection.
func (AnnotationCollection) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		MatchKeyMixin{Field: "name", MaxLen: 200},
	}
}

// Fields of the AnnotationCollection.
func (AnnotationCollection) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		// The Document it belongs to alone; none for one that spans every
		// Document. Once its owner removes the Document, the collection stays
		// its user's, on the RemovedDocument, like its highlights.
		field.UUID("document_id", uuid.UUID{}).
			Optional().
			Nillable(),
		field.UUID("removed_document_id", uuid.UUID{}).
			Optional().
			Nillable(),
		field.String("name").
			MaxLen(100).
			NotEmpty(),
		// An sRGB color in CSS hexadecimal notation, in lowercase.
		field.String("color").
			MaxLen(7).
			Match(regexp.MustCompile(`^#[0-9a-f]{6}$`)),
	}
}

// Edges of the AnnotationCollection.
func (AnnotationCollection) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("annotation_collections").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
		edge.From("document", Document.Type).
			Ref("annotation_collections").
			Field("document_id").
			Unique(),
		edge.From("removed_document", RemovedDocument.Type).
			Ref("annotation_collections").
			Field("removed_document_id").
			Unique(),
		// A highlight outlives its collections: the passage and the note are
		// worth keeping on their own.
		edge.To("entries", CollectionEntry.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes of the AnnotationCollection.
func (AnnotationCollection) Indexes() []ent.Index {
	return []ent.Index{
		// The user picks a collection by its name, so two never share one
		// where they are offered together: among those that span every
		// Document, or among one Document's own.
		index.Fields("user_id", "name").
			Unique().
			Annotations(entsql.IndexWhere("document_id IS NULL AND removed_document_id IS NULL")),
		index.Fields("document_id", "user_id", "name").
			Unique().
			Annotations(entsql.IndexWhere("document_id IS NOT NULL")),
		index.Fields("user_id", "name_key"),
		index.Fields("removed_document_id"),
	}
}

// Annotations of the AnnotationCollection.
func (AnnotationCollection) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"annotation_collection_one_document": "document_id IS NULL OR removed_document_id IS NULL",
		}),
	}
}
