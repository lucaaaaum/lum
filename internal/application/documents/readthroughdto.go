package documents

import (
	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/domain/reading"
)

// ReadThroughDto is one time the user read a document.
type ReadThroughDto struct {
	Id         uuid.UUID    `json:"id" doc:"Unique identifier of the read-through (UUIDv7)"`
	StartedOn  *reading.Day `json:"started_on,omitempty" format:"date" doc:"The day the user started to read (ISO 8601); absent when lum was not told"`
	FinishedOn *reading.Day `json:"finished_on,omitempty" format:"date" doc:"The day the user finished (ISO 8601); absent while they have not"`
}

func ReadThroughFromEntity(r *ent.ReadThrough) *ReadThroughDto {
	return &ReadThroughDto{Id: r.ID, StartedOn: r.StartedOn, FinishedOn: r.FinishedOn}
}
