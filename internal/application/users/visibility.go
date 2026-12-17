package users

import (
	"entgo.io/ent/dialect/sql"

	"lum/ent"
	"lum/ent/predicate"
	"lum/ent/user"
	"lum/ent/usersettings"
	"lum/internal/domain/auth"
	"lum/internal/domain/sharing"
)

// VisibleTo restricts a query to the accounts viewer may see: their own
// always, every one for the administrator, who manages them, and the others as
// the instance's policy says. Under user_choice, an account without saved
// settings stays private.
func VisibleTo(viewer *ent.User, policy auth.UserVisibility) predicate.User {
	if viewer.Role == auth.RoleAdmin || policy == auth.UserVisibilityPublic {
		return func(*sql.Selector) {}
	}
	if policy == auth.UserVisibilityPrivate {
		return user.ID(viewer.ID)
	}
	return user.Or(
		user.ID(viewer.ID),
		user.HasSettingsWith(usersettings.ProfileVisibilityEQ(sharing.Public)),
	)
}
