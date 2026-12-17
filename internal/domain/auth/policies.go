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
// administrator's, exists.
type Registration string

const (
	// RegistrationClosed leaves account creation to the administrator.
	RegistrationClosed Registration = "closed"
	// RegistrationOpen lets anyone who reaches the instance register.
	RegistrationOpen Registration = "open"
)

func (Registration) Values() []string {
	return []string{
		string(RegistrationClosed),
		string(RegistrationOpen),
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
