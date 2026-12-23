package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"lum/ent"
	appannotations "lum/internal/application/annotations"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/annotations"
	"lum/internal/domain/sharing"
)

type AnnotationsHandler struct {
	uow        *uow.Manager
	configured system.Configured
}

func NewAnnotationsHandler(uow *uow.Manager, configured system.Configured) *AnnotationsHandler {
	return &AnnotationsHandler{uow: uow, configured: configured}
}

type AnnotationResponse struct {
	Body *appannotations.AnnotationDto
}

type AnnotationPath struct {
	DocumentPath
	AnnotationId uuid.UUID `path:"annotation_id" doc:"Unique identifier of the annotation (UUIDv7)"`
}

type ListAnnotationsRequest struct {
	DocumentPath
	PageRequest
	UnitId       []string               `query:"unit_id,explode" maxItems:"100" doc:"Only the annotations in any of these units, so a reader asks only about what it shows"`
	Motivation   annotations.Motivation `query:"motivation" enum:"highlighting,bookmarking" doc:"Only the highlights, with or without a note, or only the bookmarks"`
	Owner        string                 `query:"owner" enum:"me,others" doc:"Only the user's own annotations (me), or only other users' (others)"`
	CollectionId []string               `query:"collection_id,explode" format:"uuid" maxItems:"100" doc:"Only the user's own highlights in any of these collections"`
	Sort         appannotations.Sort    `query:"sort" enum:"position,newest" default:"position" doc:"As the book reads (position), or the last one made first (newest)"`
}

type CreateAnnotationRequest struct {
	DocumentPath
	Body struct {
		Motivation    annotations.Motivation   `json:"motivation" enum:"highlighting,bookmarking" doc:"highlighting for a passage, with or without a note, or bookmarking for a place to come back to"`
		Body          string                   `json:"body,omitempty" maxLength:"10000" doc:"The note on a highlight, in Markdown (CommonMark with GitHub's extensions), or the name of a bookmark"`
		Visibility    *sharing.Visibility      `json:"visibility,omitempty" enum:"private,public" doc:"Who besides the user sees it: private (no one) or public (every user who sees the document and the account). Defaults to the user's default_annotation_visibility setting, or to private for a bookmark, which is never public, and while the instance keeps annotations private"`
		CollectionIds []uuid.UUID              `json:"collection_ids,omitempty" maxItems:"100" doc:"The user's collections the highlight goes in, in this order, each spanning every document or belonging to this one alone; left out, it goes in none. A bookmark goes in none"`
		Target        appannotations.TargetDto `json:"target" doc:"The passage or the place it is about"`
	}
}

type AnnotationsSummaryResponse struct {
	Body *appannotations.SummaryDto
}

type UpdateAnnotationRequest struct {
	AnnotationPath
	Body struct {
		Body          *string                   `json:"body,omitempty" maxLength:"10000" doc:"The note on a highlight, in Markdown, or the name of a bookmark; an empty string removes it"`
		CollectionIds []uuid.UUID               `json:"collection_ids,omitempty" maxItems:"100" doc:"Every one of the user's collections the highlight is in afterwards, each spanning every document or belonging to this one alone: it leaves the others, keeps its place in those it was already in and goes last in the new ones. Clear collections to leave them all"`
		Clear         []appannotations.Field    `json:"clear,omitempty" enum:"collections" doc:"Fields left without a value; a field cannot be both set and cleared"`
		Visibility    *sharing.Visibility       `json:"visibility,omitempty" enum:"private,public" doc:"Who besides the user sees it: private (no one) or public (every user who sees the document and the account)"`
		Target        *appannotations.TargetDto `json:"target,omitempty" doc:"The passage a highlight marks now, as when its user stretches or narrows it; it stays in the unit it is in, and a bookmark's place never changes"`
	}
}

func (h *AnnotationsHandler) MapEndpoints(api huma.API) {
	group := huma.NewGroup(api, "/documents/{document_id}/annotations")
	group.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Annotations")
	})
	read, write := newReadWriteRouters(group, h.uow)
	get(read, "", h.ListAnnotations, describe("Lists the annotations of a document the user sees: their own highlights, notes and bookmarks, and the public highlights and notes of the accounts they see. Only the user's own while the annotations.visibility setting is private."))
	get(read, "/summary", h.SummarizeAnnotations, describe("Counts the annotations of a document the user sees: their own, and those of others, with how many users made them. Private annotations of others are never counted."))
	post(write, "", h.CreateAnnotation, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
		o.Description = "Highlights a passage of a document the user sees, with or without a note, or bookmarks a place in it. A highlight that quotes nothing, a public bookmark, a bookmark in a collection, a collection the user does not have, one that belongs to another document alone, and a public annotation while the instance keeps them private answer 422."
	})
	patch(write, "/{annotation_id}", h.UpdateAnnotation, editorOnly("Changes the note, the visibility or the collection of an annotation, or the passage a highlight marks. Only who made it may; others who see it get 403. A new passage for a bookmark, one in another unit, and one that quotes nothing answer 422."))
	del(write, "/{annotation_id}", h.DeleteAnnotation, editorOnly("Deletes an annotation. Only who made it may; others who see it get 403."), func(o *huma.Operation) {
		o.DefaultStatus = http.StatusNoContent
	})
}

func (h *AnnotationsHandler) ListAnnotations(ctx context.Context, request *ListAnnotationsRequest) (*PageResponse[*appannotations.AnnotationDto], error) {
	viewer, client, policies, err := h.annotator(ctx, request.DocumentId)
	if err != nil {
		return nil, err
	}
	found, total, err := appannotations.List(ctx, client, viewer, policies, request.DocumentId, appannotations.Filter{
		UnitIds:       request.UnitId,
		Motivation:    request.Motivation,
		Owned:         optionalBool(request.Owner, "me"),
		CollectionIds: ids(request.CollectionId),
		Sort:          request.Sort,
	}, request.page())
	return pageOf(found, total, err, func(a *ent.Annotation) *appannotations.AnnotationDto {
		return appannotations.FromEntity(a, viewer)
	})
}

// annotator returns the user, once it is known that they see the document, and
// the policies their annotations follow.
func (h *AnnotationsHandler) annotator(ctx context.Context, documentId uuid.UUID) (*ent.User, *ent.Client, appannotations.Policies, error) {
	var policies appannotations.Policies
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, nil, policies, err
	}
	if err := requireVisibleDocument(ctx, client, viewer, documentId); err != nil {
		return nil, nil, policies, err
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, nil, policies, err
	}
	policies = appannotations.Policies{Annotations: settings.AnnotationVisibility, Users: settings.UserVisibility}
	return viewer, client, policies, nil
}

func (h *AnnotationsHandler) SummarizeAnnotations(ctx context.Context, request *DocumentPath) (*AnnotationsSummaryResponse, error) {
	viewer, client, policies, err := h.annotator(ctx, request.DocumentId)
	if err != nil {
		return nil, err
	}
	summary, err := appannotations.Summarize(ctx, client, viewer, policies, request.DocumentId)
	if err != nil {
		return nil, err
	}
	return &AnnotationsSummaryResponse{Body: appannotations.SummaryFrom(summary)}, nil
}

func (h *AnnotationsHandler) CreateAnnotation(ctx context.Context, request *CreateAnnotationRequest) (*AnnotationResponse, error) {
	viewer, client, policies, err := h.annotator(ctx, request.DocumentId)
	if err != nil {
		return nil, err
	}
	created, err := appannotations.Create(ctx, client, viewer, policies, request.DocumentId, appannotations.Draft{
		Motivation:    request.Body.Motivation,
		Body:          request.Body.Body,
		Visibility:    request.Body.Visibility,
		CollectionIds: request.Body.CollectionIds,
		Target:        request.Body.Target.Target(),
	})
	if err != nil {
		return nil, refusedAnnotation(err)
	}
	return &AnnotationResponse{Body: appannotations.FromEntity(created, viewer)}, nil
}

func refusedAnnotation(err error) error {
	switch {
	case errors.Is(err, appannotations.ErrNotOwner):
		return huma.Error403Forbidden("Only who made the annotation may change it")
	case errors.Is(err, appannotations.ErrNothingQuoted),
		errors.Is(err, appannotations.ErrBookmarkPublic),
		errors.Is(err, appannotations.ErrPublicForbidden),
		errors.Is(err, appannotations.ErrBookmarkCollected),
		errors.Is(err, appannotations.ErrNoCollection),
		errors.Is(err, appannotations.ErrCollectionOfAnotherDocument),
		errors.Is(err, appannotations.ErrSetAndCleared),
		errors.Is(err, appannotations.ErrBookmarkMoved),
		errors.Is(err, appannotations.ErrAnotherUnit):
		return huma.Error422UnprocessableEntity(err.Error())
	default:
		return err
	}
}

func (h *AnnotationsHandler) UpdateAnnotation(ctx context.Context, request *UpdateAnnotationRequest) (*AnnotationResponse, error) {
	viewer, client, policies, err := h.annotator(ctx, request.DocumentId)
	if err != nil {
		return nil, err
	}
	found, err := visibleAnnotation(ctx, client, viewer, policies, request.AnnotationPath)
	if err != nil {
		return nil, err
	}
	updated, err := appannotations.Update(ctx, client, viewer, policies, found, appannotations.Changes{
		Body:          request.Body.Body,
		Visibility:    request.Body.Visibility,
		CollectionIds: request.Body.CollectionIds,
		Clear:         request.Body.Clear,
		Target:        targetOf(request.Body.Target),
	})
	if err != nil {
		return nil, refusedAnnotation(err)
	}
	return &AnnotationResponse{Body: appannotations.FromEntity(updated, viewer)}, nil
}

// An annotation the user may not see answers 404, as if it did not exist.
func visibleAnnotation(ctx context.Context, client *ent.Client, viewer *ent.User, policies appannotations.Policies, path AnnotationPath) (*ent.Annotation, error) {
	found, err := appannotations.Find(ctx, client, viewer, policies, path.DocumentId, path.AnnotationId)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Annotation not found")
	}
	return found, err
}

func targetOf(dto *appannotations.TargetDto) *appannotations.Target {
	if dto == nil {
		return nil
	}
	target := dto.Target()
	return &target
}

func (h *AnnotationsHandler) DeleteAnnotation(ctx context.Context, request *AnnotationPath) (*struct{}, error) {
	viewer, client, policies, err := h.annotator(ctx, request.DocumentId)
	if err != nil {
		return nil, err
	}
	found, err := visibleAnnotation(ctx, client, viewer, policies, *request)
	if err != nil {
		return nil, err
	}
	return nil, refusedAnnotation(appannotations.Delete(ctx, client, viewer, found))
}
