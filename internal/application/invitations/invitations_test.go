package invitations

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"lum/ent"
	_ "lum/ent/runtime"
	"lum/internal/application/uow"
	"lum/internal/domain/auth"
	"lum/internal/infra/database"
)

var now = time.Date(1881, 1, 15, 9, 0, 0, 0, time.UTC)

// inUnit runs work in a write unit of a new database, as the API does.
func inUnit(t *testing.T, work func(context.Context, *ent.Client)) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lum.db")
	if err := database.Migrate(path); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	err = uow.NewManager(db).Write(context.Background(), func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		work(ctx, client)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func account(t *testing.T, ctx context.Context, client *ent.Client, username string, role auth.Role) *ent.User {
	t.Helper()
	created, err := client.User.Create().SetUsername(username).SetRole(role).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return created
}

func TestOnlyTheTokensDigestIsKept(t *testing.T) {
	inUnit(t, func(ctx context.Context, client *ent.Client) {
		ada := account(t, ctx, client, "ada", auth.RoleAdmin)
		created, token, err := Create(ctx, client, ada, auth.RegistrationAdminInvitations, NewInvitation{}, now)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if len(token) != 43 {
			t.Errorf("token %q has %d characters, want the 43 of 32 bytes in unpadded base64url", token, len(token))
		}
		if created.TokenHash == token || created.TokenHash != digestOf(token) {
			t.Errorf("stored %q, want the SHA-256 of the token and never the token", created.TokenHash)
		}
		_, other, _ := Create(ctx, client, ada, auth.RegistrationAdminInvitations, NewInvitation{}, now)
		if other == token {
			t.Error("two invitations got the same token")
		}
	})
}

func TestCreatingFollowsThePolicyAndTheClock(t *testing.T) {
	inUnit(t, func(ctx context.Context, client *ent.Client) {
		ada := account(t, ctx, client, "ada", auth.RoleAdmin)
		machado := account(t, ctx, client, "machado", auth.RoleMember)
		if _, _, err := Create(ctx, client, machado, auth.RegistrationAdminInvitations, NewInvitation{}, now); !errors.Is(err, ErrNotAllowed) {
			t.Errorf("a member under admin invitations: %v, want ErrNotAllowed", err)
		}
		if _, _, err := Create(ctx, client, ada, auth.RegistrationClosed, NewInvitation{}, now); !errors.Is(err, ErrNotAllowed) {
			t.Errorf("the administrator under closed: %v, want ErrNotAllowed", err)
		}
		if _, _, err := Create(ctx, client, ada, auth.RegistrationOpen, NewInvitation{ExpiresAt: &now}, now); !errors.Is(err, ErrExpiryPassed) {
			t.Errorf("expiring now: %v, want ErrExpiryPassed", err)
		}
		local := now.Add(time.Hour).In(time.FixedZone("BRT", -3*60*60))
		created, _, err := Create(ctx, client, machado, auth.RegistrationInvitations, NewInvitation{ExpiresAt: &local}, now)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if created.ExpiresAt.Location() != time.UTC || !created.ExpiresAt.Equal(local) {
			t.Errorf("expires at %v, want %v in UTC", created.ExpiresAt, local)
		}
	})
}

func TestRedeemingCountsUsesUntilTheLinkStops(t *testing.T) {
	inUnit(t, func(ctx context.Context, client *ent.Client) {
		ada := account(t, ctx, client, "ada", auth.RoleAdmin)
		two := 2
		expiry := now.Add(time.Hour)
		_, token, err := Create(ctx, client, ada, auth.RegistrationAdminInvitations, NewInvitation{MaxUses: &two, ExpiresAt: &expiry}, now)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Check(ctx, client, token, auth.RegistrationAdminInvitations, expiry); !errors.Is(err, ErrInvalid) {
			t.Errorf("at its expiry: %v, want ErrInvalid", err)
		}
		if _, err := Check(ctx, client, token, auth.RegistrationClosed, now); !errors.Is(err, ErrInvalid) {
			t.Errorf("under closed: %v, want ErrInvalid", err)
		}
		if _, err := Check(ctx, client, token+"x", auth.RegistrationAdminInvitations, now); !errors.Is(err, ErrInvalid) {
			t.Errorf("another token: %v, want ErrInvalid", err)
		}
		for use := 1; use <= two; use++ {
			redeemed, err := Redeem(ctx, client, token, auth.RegistrationAdminInvitations, now)
			if err != nil {
				t.Fatalf("use %d: %v", use, err)
			}
			if redeemed.UseCount != use {
				t.Errorf("use count = %d, want %d", redeemed.UseCount, use)
			}
		}
		if _, err := Redeem(ctx, client, token, auth.RegistrationAdminInvitations, now); !errors.Is(err, ErrInvalid) {
			t.Errorf("beyond its uses: %v, want ErrInvalid", err)
		}
	})
}

func TestRevokingKeepsTheFirstDateAndHidesOthersLinks(t *testing.T) {
	inUnit(t, func(ctx context.Context, client *ent.Client) {
		ada := account(t, ctx, client, "ada", auth.RoleAdmin)
		machado := account(t, ctx, client, "machado", auth.RoleMember)
		lima := account(t, ctx, client, "lima", auth.RoleMember)
		created, token, _ := Create(ctx, client, machado, auth.RegistrationInvitations, NewInvitation{}, now)

		if err := Revoke(ctx, client, lima, created.ID, now); !ent.IsNotFound(err) {
			t.Errorf("another member revoking: %v, want not found", err)
		}
		if err := Revoke(ctx, client, machado, created.ID, now); err != nil {
			t.Fatalf("Revoke: %v", err)
		}
		if err := Revoke(ctx, client, ada, created.ID, now.Add(time.Hour)); err != nil {
			t.Fatalf("the administrator revoking again: %v", err)
		}
		revoked := client.Invitation.GetX(ctx, created.ID)
		if revoked.RevokedAt == nil || !revoked.RevokedAt.Equal(now) {
			t.Errorf("revoked at %v, want the first revocation, %v", revoked.RevokedAt, now)
		}
		if _, err := Check(ctx, client, token, auth.RegistrationOpen, now); !errors.Is(err, ErrInvalid) {
			t.Errorf("a revoked link: %v, want ErrInvalid", err)
		}
	})
}
