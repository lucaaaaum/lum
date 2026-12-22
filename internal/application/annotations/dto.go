package annotations

import (
	"time"

	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/application/users"
	"lum/internal/domain/annotations"
	"lum/internal/domain/sharing"
)

type AnnotationDto struct {
	Id         uuid.UUID              `json:"id" doc:"Unique identifier of the annotation (UUIDv7)"`
	Motivation annotations.Motivation `json:"motivation" enum:"highlighting,bookmarking" doc:"Why it was made, after the W3C Web Annotation Vocabulary: highlighting (a passage, with or without a note) or bookmarking (a place to come back to)"`
	Visibility sharing.Visibility     `json:"visibility" enum:"private,public" doc:"Who besides its user sees it: private (no one) or public (every user who sees the document and the account), which applies only when the instance lets users choose (the annotations.visibility setting is user_choice)"`
	Body       string                 `json:"body,omitempty" doc:"The note on a highlight, in Markdown (text/markdown, CommonMark with GitHub's extensions), which clients must render without trusting any HTML in it; or the name of a bookmark, as plain text"`
	Target     TargetDto              `json:"target" doc:"The passage or the place it is about"`
	User       *users.UserSummaryDto  `json:"user" doc:"Who made it"`
	CreatedAt  time.Time              `json:"created_at" doc:"When it was made (RFC 3339, UTC)"`
	UpdatedAt  time.Time              `json:"updated_at" doc:"When it last changed (RFC 3339, UTC)"`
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

// FromEntity needs the annotation's User loaded.
func FromEntity(a *ent.Annotation) *AnnotationDto {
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
		User:      users.SummaryFromEntity(a.Edges.User),
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}
}
