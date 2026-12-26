package handlers

import (
	"context"
	"errors"

	"charm.land/log/v2"
	"entgo.io/ent/dialect/sql/sqlgraph"
	"github.com/danielgtaylor/huma/v2"

	"lum/ent"
	"lum/internal/application/uow"
)

type router struct {
	group   *huma.Group
	manager *uow.Manager
	run     func(*uow.Manager, context.Context, func(context.Context) error) error
}

func newReadWriteRouters(group *huma.Group, manager *uow.Manager) (router, router) {
	read := router{group, manager, (*uow.Manager).Read}
	write := router{group, manager, (*uow.Manager).Write}
	return read, write
}

// newSteppedRouter returns a router whose operations open their own units of
// work, for those that ask an external service between two of them, since no
// transaction may stay open across it.
func newSteppedRouter(group *huma.Group, manager *uow.Manager) router {
	return router{group, manager, func(_ *uow.Manager, ctx context.Context, run func(context.Context) error) error {
		return run(ctx)
	}}
}

type operation[Input, Output any] func(context.Context, *Input) (*Output, error)

type method[Input, Output any] func(huma.API, string, func(context.Context, *Input) (*Output, error), ...func(*huma.Operation))

func get[Input, Output any](router router, path string, operation operation[Input, Output], modifiers ...func(*huma.Operation)) {
	register(router, huma.Get[Input, Output], path, operation, modifiers)
}

func register[Input, Output any](router router, method method[Input, Output], path string, operation operation[Input, Output], modifiers []func(*huma.Operation)) {
	modifiers = append([]func(*huma.Operation){requireToken}, modifiers...)
	method(router.group, path, func(ctx context.Context, input *Input) (*Output, error) {
		var output *Output
		err := router.run(router.manager, ctx, func(ctx context.Context) error {
			var err error
			output, err = operation(ctx, input)
			return err
		})
		if err != nil {
			return nil, toStatusError(err)
		}
		return output, nil
	}, modifiers...)
}

// statusClientClosedRequest is the code nginx gives a request whose client
// left, since HTTP has none.
const statusClientClosedRequest = 499

func toStatusError(err error) error {
	var statusErr huma.StatusError
	switch {
	case errors.As(err, &statusErr):
		return err
	case ent.IsNotFound(err):
		return huma.Error404NotFound("Resource not found")
	case ent.IsValidationError(err):
		return huma.Error422UnprocessableEntity(err.Error())
	case sqlgraph.IsUniqueConstraintError(err):
		return huma.Error409Conflict("Resource already exists")
	case ent.IsConstraintError(err):
		return huma.Error422UnprocessableEntity("Referenced resource does not exist")
	case errors.Is(err, context.Canceled):
		// Whoever asked is gone, as when a screen drops the covers still on
		// their way: nobody reads the answer, and nothing failed.
		return huma.NewError(statusClientClosedRequest, "The request was cancelled")
	default:
		log.Error("operation failed", "error", err)
		return huma.Error500InternalServerError("Internal server error")
	}
}

func post[Input, Output any](router router, path string, operation operation[Input, Output], modifiers ...func(*huma.Operation)) {
	register(router, huma.Post[Input, Output], path, operation, modifiers)
}

func patch[Input, Output any](router router, path string, operation operation[Input, Output], modifiers ...func(*huma.Operation)) {
	register(router, huma.Patch[Input, Output], path, operation, modifiers)
}

func del[Input, Output any](router router, path string, operation operation[Input, Output], modifiers ...func(*huma.Operation)) {
	register(router, huma.Delete[Input, Output], path, operation, modifiers)
}

func put[Input, Output any](router router, path string, operation operation[Input, Output], modifiers ...func(*huma.Operation)) {
	register(router, huma.Put[Input, Output], path, operation, modifiers)
}
