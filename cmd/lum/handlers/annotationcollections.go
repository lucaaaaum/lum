package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"lum/ent"
	appannotations "lum/internal/application/annotations"
	"lum/internal/application/uow"
)

type AnnotationCollectionsHandler struct {
	uow *uow.Manager
}

func NewAnnotationCollectionsHandler(uow *uow.Manager) *AnnotationCollectionsHandler {
	return &AnnotationCollectionsHandler{uow: uow}
}

type AnnotationCollectionResponse struct {
	Body *appannotations.CollectionDto
}

type AnnotationCollectionPath struct {
	CollectionId uuid.UUID `path:"collection_id" doc:"Unique identifier of the collection (UUIDv7)"`
}

type ListAnnotationCollectionsRequest struct {
	PageRequest
	Query      string                         `query:"q" maxLength:"200" doc:"Only the collections whose name holds this text, ignoring case, accents and punctuation"`
	DocumentId string                         `query:"document_id" format:"uuid" doc:"Only the collections with a passage of this document"`
	UsableIn   string                         `query:"usable_in" format:"uuid" doc:"Only the collections a highlight of this document may go in: those that span every document, and those that belong to this one alone"`
	Scope      appannotations.CollectionScope `query:"scope" enum:"every_document,one_document" doc:"Only the collections that span every document (every_document), or only those of one document alone, removed from the library or not (one_document); without it, both"`
	Sort       appannotations.CollectionSort  `query:"sort" enum:"name,recent" default:"name" doc:"By name, or starting with the one that holds the last highlight made (recent), a new one counting from its creation"`
}

type CreateAnnotationCollectionRequest struct {
	Body struct {
		Name       string     `json:"name" minLength:"1" maxLength:"100" doc:"Name of the collection, unique among the user's collections that span every document, or among those of the document it belongs to"`
		Color      string     `json:"color" pattern:"^#[0-9a-fA-F]{6}$" doc:"The color of its highlights, an sRGB color in CSS hexadecimal notation, such as #ffc800"`
		DocumentId *uuid.UUID `json:"document_id,omitempty" doc:"A document the user sees, to which the collection belongs alone, taking only its highlights; without it, the collection spans every document. It never changes."`
	}
}

type UpdateAnnotationCollectionRequest struct {
	AnnotationCollectionPath
	Body struct {
		Name       *string                        `json:"name,omitempty" minLength:"1" maxLength:"100" doc:"Name of the collection, unique among the user's collections that span every document, or among those of the document it belongs to"`
		Color      *string                        `json:"color,omitempty" pattern:"^#[0-9a-fA-F]{6}$" doc:"The color of its highlights, an sRGB color in CSS hexadecimal notation, such as #ffc800"`
		Scope      appannotations.CollectionScope `json:"scope,omitempty" enum:"every_document,one_document" doc:"every_document widens a collection of one document to every document; one_document narrows a collection that spans every document to the one document all its passages are in (its narrowable_to). Without it, the scope stays."`
		DocumentId *uuid.UUID                     `json:"document_id,omitempty" doc:"With scope one_document, the document to narrow to: needed for a collection with no passage, a document the user sees, and otherwise the one its passages are in"`
	}
}

type ListCollectedAnnotationsRequest struct {
	AnnotationCollectionPath
	PageRequest
}

func (h *AnnotationCollectionsHandler) MapEndpoints(api huma.API) {
	group := huma.NewGroup(api, "/users/me/annotation-collections")
	group.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Annotation collections")
	})
	read, write := newReadWriteRouters(group, h.uow)
	get(read, "", h.ListCollections, describe("Lists the user's annotation collections: the groups they gather highlights in, each with a name and a color, across every document or within one document alone. Those of a document the user no longer sees are left out. No one else sees them."))
	post(write, "", h.CreateCollection, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
		o.Description = "Creates an annotation collection, across every document or, with document_id, within that document alone. A name the user already gave another one in the same place answers 409, and a document they do not see 422."
		o.Errors = append(o.Errors, http.StatusConflict, http.StatusUnprocessableEntity)
	})
	get(read, "/{collection_id}", h.GetCollection)
	patch(write, "/{collection_id}", h.UpdateCollection, func(o *huma.Operation) {
		o.Description = "Changes the name or the color of an annotation collection, and so the color of every highlight in it, or widens it to every document or narrows it to the one its passages are in. A name the user already gave another one in the same place answers 409; narrowing one whose passages are in several documents, or to a document the user does not see, 422."
		o.Errors = append(o.Errors, http.StatusConflict, http.StatusUnprocessableEntity)
	})
	del(write, "/{collection_id}", h.DeleteCollection, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusNoContent
		o.Description = "Deletes an annotation collection. Its highlights and their notes stay, in no collection."
	})
	get(read, "/{collection_id}/annotations", h.ListAnnotations, describe("Lists the highlights of a collection, the last one made first, each with the document it is in. Those in documents the user no longer sees are left out; those in a document removed from the library stay, with its title and authors in removed_document."))
}

func (h *AnnotationCollectionsHandler) ListCollections(ctx context.Context, request *ListAnnotationCollectionsRequest) (*PageResponse[*appannotations.CollectionDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	found, total, err := appannotations.Collections(ctx, client, viewer, appannotations.CollectionFilter{
		Query:      request.Query,
		DocumentId: optionalId(request.DocumentId),
		UsableIn:   optionalId(request.UsableIn),
		Scope:      request.Scope,
		Sort:       request.Sort,
	}, request.page())
	if err != nil {
		return nil, err
	}
	items := make([]*appannotations.CollectionDto, len(found))
	for i, collection := range found {
		if items[i], err = collectionDto(ctx, client, viewer, collection); err != nil {
			return nil, err
		}
	}
	return &PageResponse[*appannotations.CollectionDto]{Body: PageBody[*appannotations.CollectionDto]{TotalCount: total, Items: items}}, nil
}

func collectionDto(ctx context.Context, client *ent.Client, viewer *ent.User, collection *ent.AnnotationCollection) (*appannotations.CollectionDto, error) {
	count, err := appannotations.AnnotationCount(ctx, client, viewer, collection)
	if err != nil {
		return nil, err
	}
	var narrowableTo *uuid.UUID
	if collection.DocumentID == nil && collection.RemovedDocumentID == nil {
		narrowableTo, err = appannotations.PassagesDocument(ctx, client, viewer, collection)
		if errors.Is(err, appannotations.ErrPassagesInSeveralDocuments) {
			narrowableTo, err = nil, nil
		}
		if err != nil {
			return nil, err
		}
	}
	return appannotations.CollectionFromEntity(collection, count, narrowableTo), nil
}

func (h *AnnotationCollectionsHandler) CreateCollection(ctx context.Context, request *CreateAnnotationCollectionRequest) (*AnnotationCollectionResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	if id := request.Body.DocumentId; id != nil {
		visible, err := seesDocument(ctx, client, viewer, *id)
		if err != nil {
			return nil, err
		}
		if !visible {
			return nil, huma.Error422UnprocessableEntity("The collection's document does not exist")
		}
	}
	created, err := appannotations.CreateCollection(ctx, client, viewer, request.Body.DocumentId, appannotations.CollectionChanges{
		Name:  &request.Body.Name,
		Color: &request.Body.Color,
	})
	if err != nil {
		return nil, err
	}
	return collectionResponse(ctx, client, viewer, created)
}

func collectionResponse(ctx context.Context, client *ent.Client, viewer *ent.User, collection *ent.AnnotationCollection) (*AnnotationCollectionResponse, error) {
	dto, err := collectionDto(ctx, client, viewer, collection)
	if err != nil {
		return nil, err
	}
	return &AnnotationCollectionResponse{Body: dto}, nil
}

func (h *AnnotationCollectionsHandler) GetCollection(ctx context.Context, request *AnnotationCollectionPath) (*AnnotationCollectionResponse, error) {
	viewer, client, collection, err := ownCollection(ctx, request.CollectionId)
	if err != nil {
		return nil, err
	}
	return collectionResponse(ctx, client, viewer, collection)
}

// Another user's collection answers 404, as if it did not exist.
func ownCollection(ctx context.Context, collectionId uuid.UUID) (*ent.User, *ent.Client, *ent.AnnotationCollection, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	collection, err := appannotations.Collection(ctx, client, viewer, collectionId)
	if ent.IsNotFound(err) {
		return nil, nil, nil, huma.Error404NotFound("Annotation collection not found")
	}
	return viewer, client, collection, err
}

func (h *AnnotationCollectionsHandler) UpdateCollection(ctx context.Context, request *UpdateAnnotationCollectionRequest) (*AnnotationCollectionResponse, error) {
	viewer, client, collection, err := ownCollection(ctx, request.CollectionId)
	if err != nil {
		return nil, err
	}
	if id := request.Body.DocumentId; id != nil {
		if request.Body.Scope != appannotations.ScopeOneDocument {
			return nil, huma.Error422UnprocessableEntity("document_id goes only with the scope one_document")
		}
		visible, err := seesDocument(ctx, client, viewer, *id)
		if err != nil {
			return nil, err
		}
		if !visible {
			return nil, huma.Error422UnprocessableEntity("The collection's document does not exist")
		}
	}
	updated, err := appannotations.UpdateCollection(ctx, client, viewer, collection, appannotations.CollectionChanges{
		Name:  request.Body.Name,
		Color: request.Body.Color,
	})
	if err != nil {
		return nil, err
	}
	if request.Body.Scope != "" {
		updated, err = appannotations.ChangeScope(ctx, client, viewer, updated, request.Body.Scope, request.Body.DocumentId)
		if errors.Is(err, appannotations.ErrPassagesInSeveralDocuments) ||
			errors.Is(err, appannotations.ErrNarrowedToAnotherDocument) ||
			errors.Is(err, appannotations.ErrNarrowedWithoutDocument) {
			return nil, huma.Error422UnprocessableEntity(err.Error())
		}
		if err != nil {
			return nil, err
		}
	}
	return collectionResponse(ctx, client, viewer, updated)
}

func (h *AnnotationCollectionsHandler) DeleteCollection(ctx context.Context, request *AnnotationCollectionPath) (*struct{}, error) {
	_, client, collection, err := ownCollection(ctx, request.CollectionId)
	if err != nil {
		return nil, err
	}
	return nil, appannotations.DeleteCollection(ctx, client, collection)
}

func (h *AnnotationCollectionsHandler) ListAnnotations(ctx context.Context, request *ListCollectedAnnotationsRequest) (*PageResponse[*appannotations.CollectedAnnotationDto], error) {
	viewer, client, collection, err := ownCollection(ctx, request.CollectionId)
	if err != nil {
		return nil, err
	}
	found, total, err := appannotations.Collected(ctx, client, viewer, collection, request.page())
	return pageOf(found, total, err, func(a *ent.Annotation) *appannotations.CollectedAnnotationDto {
		return appannotations.CollectedFromEntity(a, viewer)
	})
}
