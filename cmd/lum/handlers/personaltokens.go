package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/personaltoken"
	"lum/internal/application/personaltokens"
	"lum/internal/application/uow"
)

type PersonalTokensHandler struct {
	uow *uow.Manager
}

func NewPersonalTokensHandler(uow *uow.Manager) *PersonalTokensHandler {
	return &PersonalTokensHandler{uow: uow}
}

type CreatePersonalTokenRequest struct {
	Body struct {
		Label     string     `json:"label" minLength:"1" maxLength:"100" doc:"A name to recognize the token by, such as the program that will use it"`
		ExpiresAt *time.Time `json:"expires_at,omitempty" doc:"When the token stops working (RFC 3339); it never expires when omitted"`
	}
}

type CreatedPersonalTokenResponse struct {
	Body struct {
		PersonalToken *personaltokens.PersonalTokenDto `json:"personal_token"`
		Secret        string                           `json:"secret" doc:"What the program sends as its bearer token. lum keeps only its digest, so this is the one time it is shown"`
	}
}

type PersonalTokenPath struct {
	TokenId uuid.UUID `path:"token_id" doc:"Unique identifier of the personal token (UUIDv7)"`
}

func (h *PersonalTokensHandler) MapEndpoints(api huma.API) {
	group := huma.NewGroup(api, "/users/me/personal-tokens")
	group.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Personal tokens")
	})
	read, write := newReadWriteRouters(group, h.uow)
	post(write, "", h.CreatePersonalToken, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
		o.Description = "Creates a token a program, such as an AI assistant, uses to act for the user on the MCP server at /mcp. It works nowhere else: this API refuses it, so whoever holds it can neither delete anything nor administer the instance."
	})
	get(read, "", h.GetPersonalTokens, describe("Lists the user's personal tokens, newest first, without their secrets."))
	del(write, "/{token_id}", h.DeletePersonalToken, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusNoContent
		o.Description = "Deletes a personal token, which stops working at once."
	})
}

func (h *PersonalTokensHandler) CreatePersonalToken(ctx context.Context, request *CreatePersonalTokenRequest) (*CreatedPersonalTokenResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	created, secret, err := personaltokens.Create(ctx, client, viewer, request.Body.Label, request.Body.ExpiresAt, time.Now().UTC())
	if errors.Is(err, personaltokens.ErrExpiryPassed) {
		return nil, huma.Error422UnprocessableEntity("The expiry must be in the future")
	}
	if err != nil {
		return nil, err
	}
	response := &CreatedPersonalTokenResponse{}
	response.Body.PersonalToken = personaltokens.FromEntity(created)
	response.Body.Secret = secret
	return response, nil
}

func (h *PersonalTokensHandler) GetPersonalTokens(ctx context.Context, request *PageRequest) (*PageResponse[*personaltokens.PersonalTokenDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	query := client.PersonalToken.Query().Where(personaltoken.UserID(viewer.ID))
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	found, err := query.
		Order(personaltoken.ByID(sql.OrderDesc())).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	return pageOf(found, total, err, func(t *ent.PersonalToken) *personaltokens.PersonalTokenDto {
		return personaltokens.FromEntity(t)
	})
}

func (h *PersonalTokensHandler) DeletePersonalToken(ctx context.Context, request *PersonalTokenPath) (*struct{}, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	return nil, personaltokens.Delete(ctx, client, viewer, request.TokenId)
}
