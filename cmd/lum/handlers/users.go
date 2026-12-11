package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"lum/ent/user"
	"lum/internal/application/uow"
	"lum/internal/application/users"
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

func (h *UsersHandler) GetUsers(ctx context.Context, request *PageRequest) (*PageResponse[*users.UserDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := client.User.Query()
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	entities, err := query.
		Order(user.ByID()).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*users.UserDto, len(entities))
	for i, entity := range entities {
		items[i] = users.FromEntity(entity)
	}
	return &PageResponse[*users.UserDto]{
		Body: PageBody[*users.UserDto]{
			TotalCount: totalCount,
			Items:      items,
		},
	}, nil
}
