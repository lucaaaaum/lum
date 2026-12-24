package users

import (
	"context"

	"lum/ent"
	"lum/ent/user"
	"lum/internal/domain/auth"
)

const localUsername = "reader"

// LocalAccount is the account of whoever sits at a computer that runs lum in
// local mode: the instance's administrator, created without a password, and
// so with no other way in, when there is no account yet. Run it in a write
// unit of work.
func LocalAccount(ctx context.Context, client *ent.Client) (*ent.User, error) {
	administrator, err := client.User.Query().
		Where(user.RoleEQ(auth.RoleAdmin)).
		Order(ent.Asc(user.FieldCreatedAt)).
		First(ctx)
	if !ent.IsNotFound(err) {
		return administrator, err
	}
	created, err := client.User.Create().
		SetUsername(localUsername).
		SetRole(auth.RoleAdmin).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return created, client.UserSettings.Create().SetUser(created).Exec(ctx)
}
