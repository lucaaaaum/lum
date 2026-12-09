package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/user"
	"lum/internal/application/uow"
)

type UsersHandler struct {
	uow *uow.Manager
}

func NewUsersHandler(uow *uow.Manager) *UsersHandler {
	return &UsersHandler{
		uow: uow,
	}
}

func (h *UsersHandler) MapEndpoints(api huma.API) {
	users := huma.NewGroup(api, "/users")
	users.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Users")
	})
	read, _ := newReadWriteRouters(users, h.uow)
	get(read, "", h.GetUsers)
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
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := client.User.Query()
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	users, err := query.
		Order(user.ByID()).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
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
