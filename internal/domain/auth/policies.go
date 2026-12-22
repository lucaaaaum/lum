package auth

// Role is what a User may administer on the instance.
type Role string

const (
	// RoleAdmin manages the instance's accounts. It never grants access to
	// another user's private Documents.
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

func (Role) Values() []string {
	return []string{
		string(RoleAdmin),
		string(RoleMember),
	}
}

// Registration says who may create an account once the first one, the
// administrator's, exists. The administrator may create accounts under every
// policy.
type Registration string

const (
	// RegistrationClosed leaves account creation to the administrator.
	RegistrationClosed Registration = "closed"
	// RegistrationAdminInvitations admits whoever holds an invitation link
	// the administrator created.
	RegistrationAdminInvitations Registration = "admin_invitations"
	// RegistrationInvitations admits whoever holds an invitation link any
	// user created.
	RegistrationInvitations Registration = "invitations"
	// RegistrationOpen lets anyone who reaches the instance register.
	RegistrationOpen Registration = "open"
)

func (Registration) Values() []string {
	return []string{
		string(RegistrationClosed),
		string(RegistrationAdminInvitations),
		string(RegistrationInvitations),
		string(RegistrationOpen),
	}
}

// AcceptsInvitationsFrom says whether the policy admits someone through an
// invitation a user of the given role created. An invitation the policy no
// longer accepts is kept, and works again if the policy returns.
func (r Registration) AcceptsInvitationsFrom(role Role) bool {
	switch r {
	case RegistrationAdminInvitations:
		return role == RoleAdmin
	case RegistrationInvitations, RegistrationOpen:
		return true
	default:
		return false
	}
}

// UserVisibility says whether the users of an instance see one another's
// accounts. Users always see their own, and the administrator sees them all.
type UserVisibility string

const (
	UserVisibilityPublic  UserVisibility = "public"
	UserVisibilityPrivate UserVisibility = "private"
	// UserVisibilityUserChoice follows each user's own profile setting.
	UserVisibilityUserChoice UserVisibility = "user_choice"
)

func (UserVisibility) Values() []string {
	return []string{
		string(UserVisibilityPublic),
		string(UserVisibilityPrivate),
		string(UserVisibilityUserChoice),
	}
}
