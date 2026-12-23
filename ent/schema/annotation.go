package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"lum/internal/domain/annotations"
	"lum/internal/domain/sharing"
)

// Annotation holds the schema definition for the Annotation entity: a passage
// a User highlighted in a Document, with or without a note, or a place they
// bookmarked, after the W3C Web Annotation Data Model.
type Annotation struct {
	ent.Schema
}

// Mixin of the Annotation.
func (Annotation) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the Annotation.
func (Annotation) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		// The Document it is on, until its owner removes it; the annotation
		// then stays its user's, on the RemovedDocument.
		field.UUID("document_id", uuid.UUID{}).
			Optional().
			Nillable(),
		field.UUID("removed_document_id", uuid.UUID{}).
			Optional().
			Nillable(),
		field.UUID("collection_id", uuid.UUID{}).
			Optional().
			Nillable(),
		field.Enum("motivation").
			GoType(annotations.Motivation("")).
			Immutable(),
		// Whether the users who see the Document and the account see the
		// annotation; it applies only when the instance lets users choose
		// (LUM_ANNOTATION_VISIBILITY=user_choice).
		field.Enum("visibility").
			GoType(sharing.Visibility("")).
			Default(string(sharing.Private)),
		// The note on a highlight, in Markdown (CommonMark and GitHub's
		// extensions), or the name of a bookmark.
		field.String("body").
			MaxLen(40000).
			Optional(),
		// The unit the passage is in, which its user may stretch or narrow
		// but never take to another unit.
		field.String("unit_id").
			MaxLen(1000).
			NotEmpty().
			Immutable(),
		// An EPUB CFI from the unit's root, a range for a highlight and a
		// point for a bookmark. A PDF's page has none.
		field.String("cfi").
			MaxLen(4000).
			Optional(),
		// The W3C TextQuoteSelector: the passage and the text around it,
		// which find it where there is no CFI and tell apart passages that
		// read the same.
		field.String("exact").
			MaxLen(40000).
			Optional(),
		field.String("prefix").
			MaxLen(200).
			Optional(),
		field.String("suffix").
			MaxLen(200).
			Optional(),
		// The fraction of the unit before the passage.
		field.Float("progression").
			Range(0, 1),
		// The fraction of the whole book before the passage, which orders a
		// Document's annotations as the book reads.
		field.Float("total_progression").
			Range(0, 1),
	}
}

// Edges of the Annotation.
func (Annotation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("annotations").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
		edge.From("document", Document.Type).
			Ref("annotations").
			Field("document_id").
			Unique(),
		edge.From("removed_document", RemovedDocument.Type).
			Ref("annotations").
			Field("removed_document_id").
			Unique(),
		edge.From("collection", AnnotationCollection.Type).
			Ref("annotations").
			Field("collection_id").
			Unique(),
	}
}

// Indexes of the Annotation.
func (Annotation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("document_id", "user_id", "total_progression"),
		index.Fields("document_id", "unit_id"),
		index.Fields("user_id"),
		index.Fields("collection_id", "created_at"),
		index.Fields("removed_document_id"),
	}
}

// Annotations of the Annotation.
func (Annotation) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"annotation_one_document":         "1 = (document_id IS NOT NULL) + (removed_document_id IS NOT NULL)",
			"annotation_bookmark_private":     "motivation <> 'bookmarking' OR visibility = 'private'",
			"annotation_bookmark_uncollected": "motivation <> 'bookmarking' OR collection_id IS NULL",
			"annotation_highlight_quotes":     "motivation <> 'highlighting' OR exact IS NOT NULL",
		}),
	}
}
