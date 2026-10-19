package handlers

import (
	"context"
	"lum/ent"
	"lum/ent/user"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type UsersHandler struct {
	entClient *ent.Client
}

func NewUsersHandler(entClient *ent.Client) *UsersHandler {
	return &UsersHandler{
		entClient: entClient,
	}
}

func (h *UsersHandler) MapEndpoints(api huma.API) {
	users := huma.NewGroup(api, "/users")
	users.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Users")
	})
	huma.Get(users, "", h.GetUsers)
}

type UserDTO struct {
	ID       uuid.UUID `json:"id" doc:"Unique identifier of the user (UUIDv7)"`
	Username string    `json:"username" doc:"Login name, normalized to lowercase (PRECIS UsernameCaseMapped, RFC 8265)"`
	Name     string    `json:"name,omitempty" doc:"Real name of the person, in natural order"`
	Bio      string    `json:"bio,omitempty" doc:"Short biography written by the user"`
}

func fromUser(u *ent.User) UserDTO {
	return UserDTO{
		ID:       u.ID,
		Username: u.Username,
		Name:     u.Name,
		Bio:      u.Bio,
	}
}

func (h *UsersHandler) GetUsers(ctx context.Context, request *PageRequest) (*PageResponse[UserDTO], error) {
	query := h.entClient.User.Query()
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		log.Errorf("failed to count users: %v", err)
		err = huma.Error500InternalServerError("Failed to count users")
		return nil, err
	}

	users, err := query.
		Order(user.ByID()).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		log.Errorf("failed to query users: %v", err)
		err = huma.Error500InternalServerError("Failed to query users")
		return nil, err
	}

	usersDTO := make([]UserDTO, len(users))
	for i, u := range users {
		usersDTO[i] = fromUser(u)
	}
	return &PageResponse[UserDTO]{
		Body: PageBody[UserDTO]{
			TotalCount: totalCount,
			Items:      usersDTO,
		},
	}, nil
}
