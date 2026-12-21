package documents

import (
	"time"

	"lum/ent"
	"lum/internal/application/users"
	"lum/internal/domain/reading"
	"lum/internal/domain/sharing"
)

// ReadingDto is the user's own reading of a document, all of it.
type ReadingDto struct {
	Status     *reading.Status    `json:"status,omitempty" enum:"want_to_read,reading,read,abandoned" doc:"Where the user stands with the document; absent until they open it or choose one"`
	Rating     *int               `json:"rating,omitempty" minimum:"1" maximum:"10" doc:"The user's rating in half stars, 1 being half a star and 10 five stars; absent when they gave none"`
	Visibility sharing.Visibility `json:"visibility" enum:"private,public" doc:"Whether the users who see the document see this reading's status, rating and progress; applies only when the instance lets users choose (the reading.visibility setting is user_choice)"`
	Position   *PositionDto       `json:"position,omitempty" doc:"Where the user stopped reading; absent when they never opened the document"`
	LastReadAt *time.Time         `json:"last_read_at,omitempty" doc:"When the reader last saved the position (RFC 3339, UTC), so a device can tell that another one read further since"`
}

// PositionDto follows Readium's Locator.
type PositionDto struct {
	UnitId           string  `json:"unit_id" doc:"Unit of the publication the reader stopped in"`
	Cfi              string  `json:"cfi,omitempty" doc:"EPUB CFI of the place within the unit, from its document's root, which finds it again whatever the screen"`
	Text             string  `json:"text,omitempty" doc:"Passage of text at the place, which finds it again when the CFI no longer does"`
	Progression      float64 `json:"progression" minimum:"0" maximum:"1" doc:"Fraction of the unit before the place"`
	TotalProgression float64 `json:"total_progression" minimum:"0" maximum:"1" doc:"How much of the whole book has been read, through the end of what the reader showed"`
}

func ReadingFromEntity(r *ent.Reading) *ReadingDto {
	return &ReadingDto{
		Status:     r.Status,
		Rating:     r.Rating,
		Visibility: r.Visibility,
		Position:   positionOf(r),
		LastReadAt: r.LastReadAt,
	}
}

func positionOf(r *ent.Reading) *PositionDto {
	if r.UnitID == nil {
		return nil
	}
	return &PositionDto{
		UnitId:           *r.UnitID,
		Cfi:              valueOf(r.Cfi),
		Text:             valueOf(r.Text),
		Progression:      valueOf(r.Progression),
		TotalProgression: valueOf(r.TotalProgression),
	}
}

func valueOf[T any](pointer *T) T {
	var value T
	if pointer != nil {
		value = *pointer
	}
	return value
}

// ReadingSummaryDto is what a reading shows beside its document, and all that
// other users ever see of it.
type ReadingSummaryDto struct {
	Status           *reading.Status `json:"status,omitempty" enum:"want_to_read,reading,read,abandoned" doc:"Where the user stands with the document"`
	Rating           *int            `json:"rating,omitempty" minimum:"1" maximum:"10" doc:"The rating in half stars, 1 being half a star and 10 five stars"`
	TotalProgression float64         `json:"total_progression" minimum:"0" maximum:"1" doc:"How much of the whole book has been read"`
}

func ReadingSummaryFromEntity(r *ent.Reading) *ReadingSummaryDto {
	return &ReadingSummaryDto{
		Status:           r.Status,
		Rating:           r.Rating,
		TotalProgression: valueOf(r.TotalProgression),
	}
}

// OtherReadingDto is another user's reading of a document, as they let others
// see it.
type OtherReadingDto struct {
	User    *users.UserSummaryDto `json:"user" doc:"Whose reading it is"`
	Reading *ReadingSummaryDto    `json:"reading"`
}

// OtherReadingFromEntity needs the reading's User loaded.
func OtherReadingFromEntity(r *ent.Reading) *OtherReadingDto {
	return &OtherReadingDto{
		User:    users.SummaryFromEntity(r.Edges.User),
		Reading: ReadingSummaryFromEntity(r),
	}
}
