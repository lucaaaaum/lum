package annotations

import (
	"time"

	"github.com/google/uuid"

	"lum/ent"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/users"
	"lum/internal/domain/annotations"
	"lum/internal/domain/sharing"
)

type AnnotationDto struct {
	Id          uuid.UUID              `json:"id" doc:"Unique identifier of the annotation (UUIDv7)"`
	Motivation  annotations.Motivation `json:"motivation" enum:"highlighting,bookmarking" doc:"Why it was made, after the W3C Web Annotation Vocabulary: highlighting (a passage, with or without a note) or bookmarking (a place to come back to)"`
	Visibility  sharing.Visibility     `json:"visibility" enum:"private,public" doc:"Who besides its user sees it: private (no one) or public (every user who sees the document and the account), which applies only when the instance lets users choose (the annotations.visibility setting is user_choice)"`
	Body        string                 `json:"body,omitempty" doc:"The note on a highlight, in Markdown (text/markdown, CommonMark with GitHub's extensions), which clients must render without trusting any HTML in it; or the name of a bookmark, as plain text"`
	Target      TargetDto              `json:"target" doc:"The passage or the place it is about"`
	Collections []CollectionSummaryDto `json:"collections,omitempty" doc:"The collections its user put the highlight in, in the order it was put in them; absent when there is none, and on another user's annotation, since collections are always private"`
	User        *users.UserSummaryDto  `json:"user" doc:"Who made it"`
	CreatedAt   time.Time              `json:"created_at" doc:"When it was made (RFC 3339, UTC)"`
	UpdatedAt   time.Time              `json:"updated_at" doc:"When it last changed (RFC 3339, UTC)"`
}

// TargetDto joins an EPUB CFI and a W3C TextQuoteSelector.
type TargetDto struct {
	UnitId           string  `json:"unit_id" minLength:"1" maxLength:"1000" doc:"Unit of the publication it is in"`
	Cfi              string  `json:"cfi,omitempty" maxLength:"4000" doc:"EPUB CFI within the unit, from its document's root: a range for a highlight, a point for a bookmark; absent where there is none, as in a PDF's page"`
	Exact            string  `json:"exact,omitempty" maxLength:"10000" doc:"The passage, with its white space collapsed; required for a highlight. For a bookmark, the text that starts at the place"`
	Prefix           string  `json:"prefix,omitempty" maxLength:"50" doc:"The text right before the passage, which tells apart passages that read the same"`
	Suffix           string  `json:"suffix,omitempty" maxLength:"50" doc:"The text right after the passage"`
	Progression      float64 `json:"progression" minimum:"0" maximum:"1" doc:"Fraction of the unit before the place"`
	TotalProgression float64 `json:"total_progression" minimum:"0" maximum:"1" doc:"Fraction of the whole book before the place, which orders the annotations of a document"`
}

// Target turns what a client sent into the target the use cases take.
func (t TargetDto) Target() Target {
	return Target(t)
}

// FromEntity needs the annotation's User and collections loaded, as List and
// Find load them.
func FromEntity(a *ent.Annotation, viewer *ent.User) *AnnotationDto {
	var collections []CollectionSummaryDto
	if a.UserID == viewer.ID {
		for _, c := range collectionsIn(a) {
			collections = append(collections, *collectionSummaryFromEntity(c))
		}
	}
	return &AnnotationDto{
		Id:         a.ID,
		Motivation: a.Motivation,
		Visibility: a.Visibility,
		Body:       a.Body,
		Target: TargetDto{
			UnitId:           a.UnitID,
			Cfi:              a.Cfi,
			Exact:            a.Exact,
			Prefix:           a.Prefix,
			Suffix:           a.Suffix,
			Progression:      a.Progression,
			TotalProgression: a.TotalProgression,
		},
		Collections: collections,
		User:        users.SummaryFromEntity(a.Edges.User),
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}
}

// SummaryDto counts the annotations of a document.
type SummaryDto struct {
	OwnCount        int `json:"own_count" doc:"How many annotations the user has on the document, bookmarks included"`
	OthersCount     int `json:"others_count" doc:"How many annotations other users have on it that the user sees; private ones are never counted"`
	OtherUsersCount int `json:"other_users_count" doc:"How many other users made those annotations"`
}

func SummaryFrom(s Summary) *SummaryDto {
	return &SummaryDto{OwnCount: s.Own, OthersCount: s.Others, OtherUsersCount: s.OtherUsers}
}

type CollectionSummaryDto struct {
	Id         uuid.UUID  `json:"id" doc:"Unique identifier of the collection (UUIDv7)"`
	Name       string     `json:"name" doc:"Name of the collection"`
	Color      string     `json:"color" doc:"The color of its highlights, an sRGB color in CSS hexadecimal notation, such as #ffc800"`
	DocumentId *uuid.UUID `json:"document_id,omitempty" doc:"The document the collection belongs to alone; absent for one that spans every document"`
}

func collectionSummaryFromEntity(c *ent.AnnotationCollection) *CollectionSummaryDto {
	return &CollectionSummaryDto{Id: c.ID, Name: c.Name, Color: c.Color, DocumentId: c.DocumentID}
}

type CollectionDto struct {
	Id              uuid.UUID                        `json:"id" doc:"Unique identifier of the collection (UUIDv7)"`
	Name            string                           `json:"name" doc:"Name of the collection, unique among the user's collections that span every document, or among those of its document"`
	Color           string                           `json:"color" doc:"The color of its highlights, an sRGB color in CSS hexadecimal notation, such as #ffc800"`
	Document        *appdocuments.DocumentSummaryDto `json:"document,omitempty" doc:"The document the collection belongs to alone, whose highlights are the only ones it takes; absent for one that spans every document"`
	RemovedDocument *RemovedDocumentDto              `json:"removed_document,omitempty" doc:"The document the collection belonged to alone, when it was removed from the library; such a collection takes no new highlight"`
	AnnotationCount int                              `json:"annotation_count" doc:"How many highlights it holds, in every document the user still sees and in those removed from the library"`
	NarrowableTo    *uuid.UUID                       `json:"narrowable_to,omitempty" doc:"For a collection that spans every document, the one document all its passages are in, to which it can be narrowed; absent when it has no passage, or they are in several documents, in a removed one or in one the user no longer sees"`
	CreatedAt       time.Time                        `json:"created_at" doc:"When the collection was created (RFC 3339, UTC)"`
	UpdatedAt       time.Time                        `json:"updated_at" doc:"When the collection was last changed (RFC 3339, UTC)"`
}

// CollectionFromEntity needs the collection's Document, with its Manifestation
// as WithManifestationSummary loads it, and its RemovedDocument, as Collection
// and Collections load them. annotationCount is how many of its highlights the
// user sees and narrowableTo the Document PassagesDocument gives, which the
// collection alone cannot tell.
func CollectionFromEntity(c *ent.AnnotationCollection, annotationCount int, narrowableTo *uuid.UUID) *CollectionDto {
	dto := &CollectionDto{
		Id:              c.ID,
		Name:            c.Name,
		Color:           c.Color,
		AnnotationCount: annotationCount,
		NarrowableTo:    narrowableTo,
		CreatedAt:       c.CreatedAt,
		UpdatedAt:       c.UpdatedAt,
	}
	if d := c.Edges.Document; d != nil {
		dto.Document = appdocuments.DocumentSummaryFromEntity(d)
	}
	if removed := c.Edges.RemovedDocument; removed != nil {
		dto.RemovedDocument = removedDocumentFromEntity(removed)
	}
	return dto
}

func removedDocumentFromEntity(removed *ent.RemovedDocument) *RemovedDocumentDto {
	return &RemovedDocumentDto{Id: removed.ID, Title: removed.Title, Authors: removed.Authors}
}

// CollectedAnnotationDto is an annotation seen from its collection, which
// gathers passages of many documents.
type CollectedAnnotationDto struct {
	AnnotationDto
	Document        *appdocuments.DocumentSummaryDto `json:"document,omitempty" doc:"The document the passage is in; absent when it was removed from the library"`
	RemovedDocument *RemovedDocumentDto              `json:"removed_document,omitempty" doc:"The document the passage was in, when it was removed from the library"`
}

// RemovedDocumentDto is what is left of a document that was removed.
type RemovedDocumentDto struct {
	Id      uuid.UUID `json:"id" doc:"Unique identifier of what is left of the document (UUIDv7), not the one the document had"`
	Title   string    `json:"title,omitempty" doc:"Title of the document, or the name its file was uploaded with; absent when it had neither"`
	Authors []string  `json:"authors,omitempty" doc:"Names of its authors, in the order of the credits"`
}

// CollectedFromEntity needs what FromEntity does and the annotation's
// Document, with its Manifestation as WithManifestationSummary loads it, or
// its RemovedDocument.
func CollectedFromEntity(a *ent.Annotation, viewer *ent.User) *CollectedAnnotationDto {
	collected := &CollectedAnnotationDto{AnnotationDto: *FromEntity(a, viewer)}
	if removed := a.Edges.RemovedDocument; removed != nil {
		collected.RemovedDocument = removedDocumentFromEntity(removed)
	} else {
		collected.Document = appdocuments.DocumentSummaryFromEntity(a.Edges.Document)
	}
	return collected
}
