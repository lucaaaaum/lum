package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/auth"
)

type ServerHandler struct {
	uow        *uow.Manager
	version    string
	configured system.Configured
	local      bool
}

func NewServerHandler(uow *uow.Manager, version string, configured system.Configured, local bool) *ServerHandler {
	return &ServerHandler{
		uow:        uow,
		version:    version,
		configured: configured,
		local:      local,
	}
}

func (h *ServerHandler) MapEndpoints(api huma.API) {
	serverGroup := huma.NewGroup(api, "/server")
	serverGroup.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Server")
	})
	read, _ := newReadWriteRouters(serverGroup, h.uow)
	get(read, "", h.GetServer, public, func(o *huma.Operation) {
		o.Description = "Describes this lum to a client before anyone logs in: its name, its version, and which screens to offer to enter it."
	})
}

type ServerResponse struct {
	Body struct {
		Name         string            `json:"name" doc:"What clients show for this lum, such as the name of the library that runs it"`
		Version      string            `json:"version" doc:"Version of lum this server runs"`
		Registration auth.Registration `json:"registration" enum:"closed,admin_invitations,invitations,open" doc:"Who may create an account: anyone (open), whoever holds an invitation link from any user (invitations) or from the administrator (admin_invitations), or only the administrator, who creates them (closed)"`
		NeedsSetup   bool              `json:"needs_setup" doc:"Whether no account exists yet, so the next one to register becomes the administrator, whatever the registration setting says"`
		Local        bool              `json:"local" doc:"Whether this lum serves only the person at its computer, who enters without an account of their own making (POST /auth/local), so a client offers no signing in or out and no accounts"`
	}
}

func (h *ServerHandler) GetServer(ctx context.Context, _ *struct{}) (*ServerResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	hasAccounts, err := client.User.Query().Exist(ctx)
	if err != nil {
		return nil, err
	}
	response := &ServerResponse{}
	response.Body.Name = settings.InstanceName
	response.Body.Version = h.version
	response.Body.Registration = settings.Registration
	response.Body.NeedsSetup = !hasAccounts
	response.Body.Local = h.local
	return response, nil
}
