package auth

import "time"

// Invitation is what decides whether an invitation link admits someone.
type Invitation struct {
	CreatorRole Role
	RevokedAt   *time.Time
	ExpiresAt   *time.Time
	// MaxUses is how many people the link admits; nil admits any number.
	MaxUses  *int
	UseCount int
}

// InvitationStatus says whether an invitation link admits someone now, and
// why not when it does not.
type InvitationStatus string

const (
	InvitationValid InvitationStatus = "valid"
	// InvitationRevoked was withdrawn by its creator or the administrator.
	InvitationRevoked InvitationStatus = "revoked"
	InvitationExpired InvitationStatus = "expired"
	// InvitationUsedUp admitted as many people as it allowed.
	InvitationUsedUp InvitationStatus = "used_up"
	// InvitationSuspended is one the registration policy in force does not
	// accept from its creator; it works again if the policy changes back.
	InvitationSuspended InvitationStatus = "suspended"
)

func (InvitationStatus) Values() []string {
	return []string{
		string(InvitationValid),
		string(InvitationRevoked),
		string(InvitationExpired),
		string(InvitationUsedUp),
		string(InvitationSuspended),
	}
}

// Status says whether the invitation admits someone at now under the policy.
// Revocation comes first, since it is final, and the policy last, since it can
// change back.
func (i Invitation) Status(policy Registration, now time.Time) InvitationStatus {
	switch {
	case i.RevokedAt != nil:
		return InvitationRevoked
	case i.ExpiresAt != nil && !now.Before(*i.ExpiresAt):
		return InvitationExpired
	case i.MaxUses != nil && i.UseCount >= *i.MaxUses:
		return InvitationUsedUp
	case !policy.AcceptsInvitationsFrom(i.CreatorRole):
		return InvitationSuspended
	default:
		return InvitationValid
	}
}
