package auth

import (
	"testing"
	"time"
)

func TestOnlyTheAcceptingPoliciesAdmitInvitations(t *testing.T) {
	tests := []struct {
		policy      Registration
		admin, user bool
	}{
		{RegistrationClosed, false, false},
		{RegistrationAdminInvitations, true, false},
		{RegistrationInvitations, true, true},
		{RegistrationOpen, true, true},
	}
	for _, tt := range tests {
		if got := tt.policy.AcceptsInvitationsFrom(RoleAdmin); got != tt.admin {
			t.Errorf("%s accepts the administrator's: %v, want %v", tt.policy, got, tt.admin)
		}
		if got := tt.policy.AcceptsInvitationsFrom(RoleMember); got != tt.user {
			t.Errorf("%s accepts a member's: %v, want %v", tt.policy, got, tt.user)
		}
	}
}

func TestTheStatusOfAnInvitation(t *testing.T) {
	now := time.Date(1899, 3, 1, 12, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	one, two := 1, 2
	tests := []struct {
		name       string
		invitation Invitation
		policy     Registration
		want       InvitationStatus
	}{
		{"unlimited", Invitation{CreatorRole: RoleMember}, RegistrationInvitations, InvitationValid},
		{"before its expiry and under its uses", Invitation{CreatorRole: RoleAdmin, ExpiresAt: &future, MaxUses: &two, UseCount: 1}, RegistrationAdminInvitations, InvitationValid},
		{"revoked, even past its expiry", Invitation{CreatorRole: RoleAdmin, RevokedAt: &past, ExpiresAt: &past}, RegistrationOpen, InvitationRevoked},
		{"at its expiry", Invitation{CreatorRole: RoleAdmin, ExpiresAt: &now}, RegistrationOpen, InvitationExpired},
		{"used up", Invitation{CreatorRole: RoleAdmin, MaxUses: &one, UseCount: 1}, RegistrationOpen, InvitationUsedUp},
		{"a member's under admin invitations", Invitation{CreatorRole: RoleMember}, RegistrationAdminInvitations, InvitationSuspended},
		{"the administrator's under closed", Invitation{CreatorRole: RoleAdmin}, RegistrationClosed, InvitationSuspended},
	}
	for _, tt := range tests {
		if got := tt.invitation.Status(tt.policy, now); got != tt.want {
			t.Errorf("%s: status = %q, want %q", tt.name, got, tt.want)
		}
	}
}
