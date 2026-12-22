package invitations

import (
	"time"

	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/application/users"
	"lum/internal/domain/auth"
)

type InvitationDto struct {
	Id        uuid.UUID             `json:"id" doc:"Unique identifier of the invitation (UUIDv7)"`
	Label     *string               `json:"label,omitempty" doc:"Name its creator gave the link, seen only by them and the administrator"`
	Creator   *users.UserSummaryDto `json:"creator" doc:"Who created the link"`
	CreatedAt time.Time             `json:"created_at" doc:"When the link was created (RFC 3339, UTC)"`
	ExpiresAt *time.Time            `json:"expires_at,omitempty" doc:"When the link stops admitting anyone (RFC 3339, UTC); absent when it never expires"`
	MaxUses   *int                  `json:"max_uses,omitempty" doc:"How many accounts the link may create; absent when there is no limit"`
	UseCount  int                   `json:"use_count" doc:"How many accounts were created through the link"`
	RevokedAt *time.Time            `json:"revoked_at,omitempty" doc:"When the link was revoked (RFC 3339, UTC)"`
	Status    auth.InvitationStatus `json:"status" enum:"valid,revoked,expired,used_up,suspended" doc:"Whether the link admits someone now: valid, or revoked, expired, used_up (as many accounts as allowed were created) or suspended (the auth.registration setting accepts no link from its creator now; it works again if the setting changes back)"`
}

// FromEntity reads the creator edge, which the query must load.
func FromEntity(i *ent.Invitation, policy auth.Registration, now time.Time) *InvitationDto {
	return &InvitationDto{
		Id:        i.ID,
		Label:     i.Label,
		Creator:   users.SummaryFromEntity(i.Edges.Creator),
		CreatedAt: i.CreatedAt,
		ExpiresAt: i.ExpiresAt,
		MaxUses:   i.MaxUses,
		UseCount:  i.UseCount,
		RevokedAt: i.RevokedAt,
		Status:    Domain(i).Status(policy, now),
	}
}
