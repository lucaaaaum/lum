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
	"lum/ent/invitation"
	"lum/internal/application/invitations"
	"lum/internal/application/system"
	"lum/internal/application/uow"
)

type InvitationsHandler struct {
	uow        *uow.Manager
	configured system.Configured
}

func NewInvitationsHandler(uow *uow.Manager, configured system.Configured) *InvitationsHandler {
	return &InvitationsHandler{uow: uow, configured: configured}
}

type CreateInvitationRequest struct {
	Body struct {
		Label     *string    `json:"label,omitempty" minLength:"1" maxLength:"100" doc:"A name to recognize the link by, such as who it is for; seen only by its creator and the administrator"`
		ExpiresAt *time.Time `json:"expires_at,omitempty" doc:"When the link stops admitting anyone (RFC 3339); it never expires when omitted"`
		MaxUses   *int       `json:"max_uses,omitempty" minimum:"1" doc:"How many accounts the link may create; no limit when omitted"`
	}
}

type CreatedInvitationResponse struct {
	Body struct {
		Invitation *invitations.InvitationDto `json:"invitation"`
		Token      string                     `json:"token" doc:"The secret the link carries. lum keeps only its digest, so this is the one time it is shown"`
	}
}

type InvitationPath struct {
	InvitationId uuid.UUID `path:"invitation_id" doc:"Unique identifier of the invitation (UUIDv7)"`
}

func (h *InvitationsHandler) MapEndpoints(api huma.API) {
	tag := func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Invitations")
	}
	mine := huma.NewGroup(api, "/users/me/invitations")
	mine.UseSimpleModifier(tag)
	readMine, writeMine := newReadWriteRouters(mine, h.uow)
	post(writeMine, "", h.CreateInvitation, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
		o.Description = "Creates an invitation link. The auth.registration setting decides who may: the administrator alone under admin_invitations, any user under invitations and open, and nobody under closed (403)."
		o.Errors = append(o.Errors, http.StatusForbidden)
	})
	get(readMine, "", h.GetMyInvitations, func(o *huma.Operation) {
		o.Description = "Lists the links the user created, whatever their status, newest first."
	})

	all := huma.NewGroup(api, "/invitations")
	all.UseSimpleModifier(tag)
	read, write := newReadWriteRouters(all, h.uow)
	get(read, "", h.GetValidInvitations, adminOnly, func(o *huma.Operation) {
		o.Description = "Lists every link of the instance that admits someone now, newest first."
	})
	del(write, "/{invitation_id}", h.RevokeInvitation, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusNoContent
		o.Description = "Revokes a link for good. Its creator may, and the administrator may revoke any; the link stays listed to its creator as revoked, with the accounts it created. A link the user may not revoke answers 404."
	})
}

func (h *InvitationsHandler) CreateInvitation(ctx context.Context, request *CreateInvitationRequest) (*CreatedInvitationResponse, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	created, token, err := invitations.Create(ctx, client, viewer, settings.Registration, invitations.NewInvitation{
		Label:     request.Body.Label,
		ExpiresAt: request.Body.ExpiresAt,
		MaxUses:   request.Body.MaxUses,
	}, now)
	switch {
	case errors.Is(err, invitations.ErrNotAllowed):
		return nil, huma.Error403Forbidden("The registration setting accepts no invitation link from you")
	case errors.Is(err, invitations.ErrExpiryPassed):
		return nil, huma.Error422UnprocessableEntity("The expiry must be in the future")
	case err != nil:
		return nil, err
	}
	response := &CreatedInvitationResponse{}
	response.Body.Invitation = invitations.FromEntity(created, settings.Registration, now)
	response.Body.Token = token
	return response, nil
}

func (h *InvitationsHandler) GetMyInvitations(ctx context.Context, request *PageRequest) (*PageResponse[*invitations.InvitationDto], error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	return h.page(ctx, client, client.Invitation.Query().Where(invitation.CreatorID(viewer.ID)), request, time.Now().UTC())
}

func (h *InvitationsHandler) page(ctx context.Context, client *ent.Client, query *ent.InvitationQuery, request *PageRequest, now time.Time) (*PageResponse[*invitations.InvitationDto], error) {
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	entities, err := query.
		WithCreator().
		Order(invitation.ByID(sql.OrderDesc())).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]*invitations.InvitationDto, len(entities))
	for i, entity := range entities {
		items[i] = invitations.FromEntity(entity, settings.Registration, now)
	}
	return &PageResponse[*invitations.InvitationDto]{
		Body: PageBody[*invitations.InvitationDto]{TotalCount: totalCount, Items: items},
	}, nil
}

func (h *InvitationsHandler) GetValidInvitations(ctx context.Context, request *PageRequest) (*PageResponse[*invitations.InvitationDto], error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireAdmin(viewer); err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	return h.page(ctx, client, client.Invitation.Query().Where(invitations.Valid(settings.Registration, now)), request, now)
}

func (h *InvitationsHandler) RevokeInvitation(ctx context.Context, request *InvitationPath) (*struct{}, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	return nil, invitations.Revoke(ctx, client, viewer, request.InvitationId, time.Now().UTC())
}
