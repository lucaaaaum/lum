package users

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/domain/auth"
	"lum/internal/domain/sharing"
)

// ErrRegistrationClosed is returned when someone registers on an instance
// that leaves account creation to its administrator.
var ErrRegistrationClosed = errors.New("registration is closed")

// NewAccount is what creating an account takes. The password arrives already
// hashed, so the plain password never reaches the application.
type NewAccount struct {
	Username     string
	PasswordHash string
	Name         *string
	Bio          *string
	// ProfileVisibility is the user's own choice, used when the instance lets
	// users choose; unset keeps the default.
	ProfileVisibility *sharing.Visibility
	// InvitationId names the invitation the account comes through, which the
	// caller already redeemed against the policy.
	InvitationId *uuid.UUID
}

// Register creates an account for someone registering on their own. The first
// account of an instance becomes its administrator, whatever the policy, so a
// new instance can always be set up; after it, an account coming through a
// redeemed invitation is admitted, and any other follows the policy. Run it in
// a write unit of work: the count and the insert must not interleave with
// another registration.
func Register(ctx context.Context, client *ent.Client, registration auth.Registration, account NewAccount) (*ent.User, error) {
	exists, err := client.User.Query().Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !exists {
		return CreateAccount(ctx, client, account, auth.RoleAdmin)
	}
	if account.InvitationId == nil && registration != auth.RegistrationOpen {
		return nil, ErrRegistrationClosed
	}
	return CreateAccount(ctx, client, account, auth.RoleMember)
}

// CreateAccount creates the User with its password and settings.
func CreateAccount(ctx context.Context, client *ent.Client, account NewAccount, role auth.Role) (*ent.User, error) {
	created, err := client.User.Create().
		SetUsername(account.Username).
		SetNillableName(account.Name).
		SetNillableBio(account.Bio).
		SetRole(role).
		SetNillableInvitationID(account.InvitationId).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := client.UserPassword.Create().
		SetUser(created).
		SetHash(account.PasswordHash).
		Save(ctx); err != nil {
		return nil, err
	}
	if _, err := client.UserSettings.Create().
		SetUser(created).
		SetNillableProfileVisibility(account.ProfileVisibility).
		Save(ctx); err != nil {
		return nil, err
	}
	return created, nil
}
