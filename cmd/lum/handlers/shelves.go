package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/application/shelves"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/auth"
	"lum/internal/domain/sharing"
)

type ShelvesHandler struct {
	uow        *uow.Manager
	configured system.Configured
}

func NewShelvesHandler(uow *uow.Manager, configured system.Configured) *ShelvesHandler {
	return &ShelvesHandler{uow: uow, configured: configured}
}

type ShelfResponse struct {
	Body *shelves.ShelfDto
}

type ShelfPath struct {
	ShelfId uuid.UUID `path:"shelf_id" doc:"Unique identifier of the shelf (UUIDv7)"`
}

type ShelfDocumentPath struct {
	ShelfPath
	DocumentPath
}

type ListShelvesRequest struct {
	PageRequest
	OwnerId    string   `query:"owner_id" format:"uuid" doc:"Only the shelves of this user"`
	Instance   string   `query:"instance" enum:"true,false" doc:"Only the instance's shelves (true), or only the users' (false)"`
	DocumentId string   `query:"document_id" format:"uuid" doc:"Only the shelves this document is on"`
	Query      string   `query:"q" maxLength:"200" doc:"Only the shelves whose name holds this text, ignoring case, accents and punctuation"`
	Editable   string   `query:"editable" enum:"true,false" doc:"Only the shelves the user may change (true): their own, and the instance's for the administrator; or only those they may not (false)"`
	Owner      string   `query:"owner" enum:"me,others" doc:"Only the user's own shelves (me), or only other users' (others); the instance's are neither"`
	Id         []string `query:"id,explode" format:"uuid" maxItems:"100" doc:"Only these shelves, so a screen can ask about those it shows"`
}

type CreateShelfRequest struct {
	Body struct {
		Name        string              `json:"name" minLength:"1" maxLength:"100" doc:"Name of the shelf"`
		Description string              `json:"description,omitempty" maxLength:"4000" doc:"Free-text description of the shelf"`
		Visibility  *sharing.Visibility `json:"visibility,omitempty" enum:"private,public" doc:"Who besides the owner sees the shelf: private (no one) or public (every user who sees the account). Defaults to the user's default_shelf_visibility setting; ignored for the instance's shelves, which are public"`
		Instance    bool                `json:"instance,omitempty" doc:"Whether the shelf belongs to the instance, for every user to see, rather than to the user; only the administrator may create one"`
	}
}

type UpdateShelfRequest struct {
	ShelfPath
	Body struct {
		Name        *string             `json:"name,omitempty" minLength:"1" maxLength:"100" doc:"Name of the shelf"`
		Description *string             `json:"description,omitempty" maxLength:"4000" doc:"Free-text description of the shelf; an empty string removes it"`
		Visibility  *sharing.Visibility `json:"visibility,omitempty" enum:"private,public" doc:"Who besides the owner sees the shelf: private (no one) or public (every user who sees the account); ignored for the instance's shelves, which are public"`
	}
}

func (h *ShelvesHandler) MapEndpoints(api huma.API) {
	shelvesGroup := huma.NewGroup(api, "/shelves")
	shelvesGroup.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Shelves")
	})
	read, write := newReadWriteRouters(shelvesGroup, h.uow)
	get(read, "", h.ListShelves, describe("Lists the shelves the user sees: the instance's first, then their own, then the public ones of the accounts they see, each by name. The documents of a shelf are listed with GET /documents?shelf_id=."))
	post(write, "", h.CreateShelf, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
		o.Description = "Creates a shelf of the user's, or of the instance's, which only the administrator may (403 for anyone else)."
		o.Errors = append(o.Errors, http.StatusForbidden)
	})
	get(read, "/{shelf_id}", h.GetShelf)
	patch(write, "/{shelf_id}", h.UpdateShelf, editorOnly("Changes a shelf. Only its owner may, and the administrator for the instance's; others who see it get 403."))
	del(write, "/{shelf_id}", h.DeleteShelf, editorOnly("Deletes a shelf; its documents stay in the library. Only its owner may, and the administrator for the instance's."), func(o *huma.Operation) {
		o.DefaultStatus = http.StatusNoContent
	})
	put(write, "/{shelf_id}/documents/{document_id}", h.PutDocument, editorOnly("Puts a document the user sees on a shelf they may change; a document already there stays as it was. A document the user does not see answers 404."), func(o *huma.Operation) {
		o.DefaultStatus = http.StatusNoContent
	})
	del(write, "/{shelf_id}/documents/{document_id}", h.RemoveDocument, editorOnly("Takes a document off a shelf the user may change; the document stays in the library."), func(o *huma.Operation) {
		o.DefaultStatus = http.StatusNoContent
	})
}

func editorOnly(description string) func(*huma.Operation) {
	return func(o *huma.Operation) {
		o.Description = description
		o.Errors = append(o.Errors, http.StatusForbidden)
	}
}

func (h *ShelvesHandler) ListShelves(ctx context.Context, request *ListShelvesRequest) (*PageResponse[*shelves.ShelfDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	policy, err := h.userVisibility(ctx, client)
	if err != nil {
		return nil, err
	}
	filter := shelves.Filter{
		OwnerId:    optionalId(request.OwnerId),
		DocumentId: optionalId(request.DocumentId),
		Query:      request.Query,
		Editable:   optionalBool(request.Editable, "true"),
		Owned:      optionalBool(request.Owner, "me"),
		Ids:        ids(request.Id),
	}
	if request.Instance != "" {
		instance := request.Instance == "true"
		filter.Instance = &instance
	}
	found, total, err := shelves.List(ctx, client, viewer, policy, filter, request.page())
	if err != nil {
		return nil, err
	}
	items := make([]*shelves.ShelfDto, len(found))
	for i, shelf := range found {
		if items[i], err = shelfDto(ctx, client, viewer, shelf); err != nil {
			return nil, err
		}
	}
	return &PageResponse[*shelves.ShelfDto]{Body: PageBody[*shelves.ShelfDto]{TotalCount: total, Items: items}}, nil
}

func (h *ShelvesHandler) userVisibility(ctx context.Context, client *ent.Client) (auth.UserVisibility, error) {
	instance, err := system.Current(ctx, client, h.configured)
	return instance.UserVisibility, err
}

func shelfDto(ctx context.Context, client *ent.Client, viewer *ent.User, shelf *ent.Shelf) (*shelves.ShelfDto, error) {
	count, err := shelves.DocumentCount(ctx, client, viewer, shelf)
	if err != nil {
		return nil, err
	}
	return shelves.FromEntity(shelf, count, shelves.Editable(viewer, shelf)), nil
}

func (h *ShelvesHandler) CreateShelf(ctx context.Context, request *CreateShelfRequest) (*ShelfResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	shelf, err := shelves.Create(ctx, client, viewer, request.Body.Instance, shelves.Changes{
		Name:        &request.Body.Name,
		Description: &request.Body.Description,
		Visibility:  request.Body.Visibility,
	})
	if err != nil {
		return nil, forbidden(err)
	}
	return shelfResponse(ctx, client, viewer, shelf)
}

func forbidden(err error) error {
	if errors.Is(err, shelves.ErrNotEditable) {
		return huma.Error403Forbidden("Only the shelf's owner may change it, and only the administrator the instance's shelves")
	}
	return err
}

func shelfResponse(ctx context.Context, client *ent.Client, viewer *ent.User, shelf *ent.Shelf) (*ShelfResponse, error) {
	dto, err := shelfDto(ctx, client, viewer, shelf)
	if err != nil {
		return nil, err
	}
	return &ShelfResponse{Body: dto}, nil
}

func (h *ShelvesHandler) GetShelf(ctx context.Context, request *ShelfPath) (*ShelfResponse, error) {
	viewer, client, shelf, err := h.visibleShelf(ctx, request.ShelfId)
	if err != nil {
		return nil, err
	}
	return shelfResponse(ctx, client, viewer, shelf)
}

// A shelf the user may not see answers 404, as if it did not exist.
func (h *ShelvesHandler) visibleShelf(ctx context.Context, shelfId uuid.UUID) (*ent.User, *ent.Client, *ent.Shelf, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	policy, err := h.userVisibility(ctx, client)
	if err != nil {
		return nil, nil, nil, err
	}
	shelf, err := shelves.Find(ctx, client, viewer, policy, shelfId)
	if ent.IsNotFound(err) {
		return nil, nil, nil, huma.Error404NotFound("Shelf not found")
	}
	return viewer, client, shelf, err
}

func (h *ShelvesHandler) UpdateShelf(ctx context.Context, request *UpdateShelfRequest) (*ShelfResponse, error) {
	viewer, client, shelf, err := h.visibleShelf(ctx, request.ShelfId)
	if err != nil {
		return nil, err
	}
	updated, err := shelves.Update(ctx, viewer, shelf, shelves.Changes{
		Name:        request.Body.Name,
		Description: request.Body.Description,
		Visibility:  request.Body.Visibility,
	})
	if err != nil {
		return nil, forbidden(err)
	}
	return shelfResponse(ctx, client, viewer, updated)
}

func (h *ShelvesHandler) DeleteShelf(ctx context.Context, request *ShelfPath) (*struct{}, error) {
	viewer, client, shelf, err := h.visibleShelf(ctx, request.ShelfId)
	if err != nil {
		return nil, err
	}
	return nil, forbidden(shelves.Delete(ctx, client, viewer, shelf))
}

func (h *ShelvesHandler) PutDocument(ctx context.Context, request *ShelfDocumentPath) (*struct{}, error) {
	viewer, client, shelf, err := h.visibleShelf(ctx, request.ShelfId)
	if err != nil {
		return nil, err
	}
	err = shelves.Put(ctx, client, viewer, shelf, request.DocumentId)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Document not found")
	}
	return nil, forbidden(err)
}

func (h *ShelvesHandler) RemoveDocument(ctx context.Context, request *ShelfDocumentPath) (*struct{}, error) {
	viewer, client, shelf, err := h.visibleShelf(ctx, request.ShelfId)
	if err != nil {
		return nil, err
	}
	return nil, forbidden(shelves.Remove(ctx, client, viewer, shelf, request.DocumentId))
}
