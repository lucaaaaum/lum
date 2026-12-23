package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/document"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/reading"
	"lum/internal/domain/sharing"
)

type ReadingsHandler struct {
	uow        *uow.Manager
	configured system.Configured
}

func NewReadingsHandler(uow *uow.Manager, configured system.Configured) *ReadingsHandler {
	return &ReadingsHandler{uow: uow, configured: configured}
}

type ReadingResponse struct {
	Body *appdocuments.ReadingDto
}

type SavePositionRequest struct {
	DocumentPath
	Body struct {
		UnitId           string  `json:"unit_id" minLength:"1" maxLength:"1000" doc:"Unit of the publication the reader stopped in"`
		Cfi              *string `json:"cfi,omitempty" minLength:"1" maxLength:"4000" doc:"EPUB CFI of the place within the unit, from its document's root; left out when the reader cannot tell it"`
		Text             *string `json:"text,omitempty" minLength:"1" maxLength:"250" doc:"Passage of text at the place, which finds it again when the CFI no longer does"`
		Progression      float64 `json:"progression" minimum:"0" maximum:"1" doc:"Fraction of the unit before the place"`
		TotalProgression float64 `json:"total_progression" minimum:"0" maximum:"1" doc:"How much of the whole book has been read, through the end of what the reader shows; 1 marks the reading as read"`
	}
}

type UpdateReadingRequest struct {
	DocumentPath
	Body struct {
		Status     *reading.Status             `json:"status,omitempty" enum:"want_to_read,reading,read,abandoned" doc:"Where the user stands with the document"`
		Rating     *int                        `json:"rating,omitempty" minimum:"1" maximum:"10" doc:"The user's rating in half stars, 1 being half a star and 10 five stars"`
		Visibility *sharing.Visibility         `json:"visibility,omitempty" enum:"private,public" doc:"Whether the users who see the document see this reading's status, rating and progress; applies only when the instance lets users choose (the reading.visibility setting is user_choice)"`
		Clear      []appdocuments.ReadingField `json:"clear,omitempty" enum:"status,rating" doc:"Fields left without a value; a field cannot be both set and cleared"`
	}
}

type GetReadingsRequest struct {
	DocumentPath
	PageRequest
}

func (h *ReadingsHandler) MapEndpoints(api huma.API) {
	readingsGroup := huma.NewGroup(api, "/documents/{document_id}")
	readingsGroup.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Readings")
	})
	read, write := newReadWriteRouters(readingsGroup, h.uow)
	get(read, "/reading", h.GetReading, func(o *huma.Operation) {
		o.Description = "The user's reading of a document: status, rating, visibility and where they stopped. A document never read answers a reading with nothing read and the user's default visibility."
	})
	put(write, "/reading/position", h.SavePosition, func(o *huma.Operation) {
		o.Description = "Saves where the user stopped reading a document. Opening a document without a status, or one the user wants to read, marks it as being read, and reaching its end marks it as read; any other status the user chose stays."
	})
	patch(write, "/reading", h.UpdateReading, func(o *huma.Operation) {
		o.Description = "Changes the user's status, rating or visibility on a document; fields left out stay as they are, and those listed in clear are left without a value."
		o.Errors = append(o.Errors, http.StatusUnprocessableEntity)
	})
	get(read, "/readings", h.GetReadings, func(o *huma.Operation) {
		o.Description = "Lists, by username, the readings of a document other users let the user see: their status, rating and progress, never where they stopped. None while the reading.visibility setting is private."
	})
}

func (h *ReadingsHandler) GetReading(ctx context.Context, request *GetDocumentRequest) (*ReadingResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireVisibleDocument(ctx, client, viewer, request.DocumentId); err != nil {
		return nil, err
	}
	found, err := appdocuments.Reading(ctx, client, viewer.ID, request.DocumentId)
	if err != nil {
		return nil, err
	}
	return &ReadingResponse{Body: appdocuments.ReadingFromEntity(found)}, nil
}

// A Document the user may not see answers 404, as if it did not exist.
func requireVisibleDocument(ctx context.Context, client *ent.Client, viewer *ent.User, documentId uuid.UUID) error {
	visible, err := seesDocument(ctx, client, viewer, documentId)
	if err != nil {
		return err
	}
	if !visible {
		return huma.Error404NotFound("Document not found")
	}
	return nil
}

func seesDocument(ctx context.Context, client *ent.Client, viewer *ent.User, documentId uuid.UUID) (bool, error) {
	return client.Document.Query().
		Where(document.IDEQ(documentId), appdocuments.VisibleTo(viewer.ID)).
		Exist(ctx)
}

func (h *ReadingsHandler) SavePosition(ctx context.Context, request *SavePositionRequest) (*ReadingResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireVisibleDocument(ctx, client, viewer, request.DocumentId); err != nil {
		return nil, err
	}
	saved, err := appdocuments.SavePosition(ctx, client, viewer.ID, request.DocumentId, appdocuments.Position{
		UnitId:           request.Body.UnitId,
		Cfi:              request.Body.Cfi,
		Text:             request.Body.Text,
		Progression:      request.Body.Progression,
		TotalProgression: request.Body.TotalProgression,
	})
	if err != nil {
		return nil, err
	}
	return &ReadingResponse{Body: appdocuments.ReadingFromEntity(saved)}, nil
}

func (h *ReadingsHandler) UpdateReading(ctx context.Context, request *UpdateReadingRequest) (*ReadingResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireVisibleDocument(ctx, client, viewer, request.DocumentId); err != nil {
		return nil, err
	}
	updated, err := appdocuments.UpdateReading(ctx, client, viewer.ID, request.DocumentId, appdocuments.ReadingChanges{
		Status:     request.Body.Status,
		Rating:     request.Body.Rating,
		Visibility: request.Body.Visibility,
		Clear:      request.Body.Clear,
	})
	if errors.Is(err, appdocuments.ErrSetAndCleared) {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}
	if err != nil {
		return nil, err
	}
	return &ReadingResponse{Body: appdocuments.ReadingFromEntity(updated)}, nil
}

func (h *ReadingsHandler) GetReadings(ctx context.Context, request *GetReadingsRequest) (*PageResponse[*appdocuments.OtherReadingDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireVisibleDocument(ctx, client, viewer, request.DocumentId); err != nil {
		return nil, err
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	policies := appdocuments.ReadingPolicies{Readings: settings.ReadingVisibility, Users: settings.UserVisibility}
	readings, total, err := appdocuments.ReadingsOfOthers(ctx, client, viewer, request.DocumentId, policies, request.page())
	if err != nil {
		return nil, err
	}
	items := make([]*appdocuments.OtherReadingDto, len(readings))
	for i, found := range readings {
		items[i] = appdocuments.OtherReadingFromEntity(found)
	}
	return &PageResponse[*appdocuments.OtherReadingDto]{Body: PageBody[*appdocuments.OtherReadingDto]{TotalCount: total, Items: items}}, nil
}
