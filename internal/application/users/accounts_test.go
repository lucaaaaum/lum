package users

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"lum/ent"
	_ "lum/ent/runtime"
	"lum/ent/user"
	"lum/internal/application/uow"
	"lum/internal/domain/auth"
	"lum/internal/infra/database"
)

func openManager(t *testing.T) *uow.Manager {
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
	return uow.NewManager(db)
}

func write[T any](t *testing.T, manager *uow.Manager, work func(context.Context, *ent.Client) (T, error)) (T, error) {
	t.Helper()
	var result T
	err := manager.Write(context.Background(), func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		result, err = work(ctx, client)
		return err
	})
	return result, err
}

func register(registration auth.Registration, username string) func(context.Context, *ent.Client) (*ent.User, error) {
	return func(ctx context.Context, client *ent.Client) (*ent.User, error) {
		return Register(ctx, client, registration, NewAccount{Username: username, PasswordHash: "$argon2id$hash"})
	}
}

func TestTheFirstAccountIsTheAdministratorWhateverThePolicy(t *testing.T) {
	manager := openManager(t)

	first, err := write(t, manager, register(auth.RegistrationClosed, "machado"))
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if first.Role != auth.RoleAdmin {
		t.Errorf("role = %q, want admin", first.Role)
	}
	if _, err := write(t, manager, register(auth.RegistrationClosed, "capitu")); !errors.Is(err, ErrRegistrationClosed) {
		t.Errorf("second Register on a closed instance = %v, want ErrRegistrationClosed", err)
	}
	member, err := write(t, manager, register(auth.RegistrationOpen, "capitu"))
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if member.Role != auth.RoleMember {
		t.Errorf("role = %q, want member", member.Role)
	}
	if _, err := write(t, manager, register(auth.RegistrationOpen, "Capitu")); !ent.IsConstraintError(err) {
		t.Errorf("Register of a taken username = %v, want a constraint error", err)
	}
}

func TestSimultaneousFirstRegistrationsMakeOneAdministrator(t *testing.T) {
	manager := openManager(t)

	const registrations = 5
	var wg sync.WaitGroup
	errs := make(chan error, registrations)
	for i := range registrations {
		wg.Go(func() {
			_, err := write(t, manager, register(auth.RegistrationOpen, fmt.Sprintf("bentinho%d", i)))
			errs <- err
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("Register: %v", err)
		}
	}

	admins, err := write(t, manager, func(ctx context.Context, client *ent.Client) (int, error) {
		return client.User.Query().Where(user.RoleEQ(auth.RoleAdmin)).Count(ctx)
	})
	if err != nil {
		t.Fatal(err)
	}
	if admins != 1 {
		t.Errorf("administrators = %d, want 1", admins)
	}
}

func TestAnInvitedAccountIsAdmittedWhateverThePolicy(t *testing.T) {
	manager := openManager(t)
	admin, err := write(t, manager, register(auth.RegistrationClosed, "machado"))
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.Invitation, error) {
		return client.Invitation.Create().SetCreator(admin).SetTokenHash("digest").Save(ctx)
	})
	if err != nil {
		t.Fatal(err)
	}

	invited, err := write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.User, error) {
		return Register(ctx, client, auth.RegistrationClosed, NewAccount{Username: "capitu", PasswordHash: "$argon2id$hash", InvitationId: &invitation.ID})
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if invited.Role != auth.RoleMember || invited.InvitationID == nil || *invited.InvitationID != invitation.ID {
		t.Errorf("account = %+v, want a member who came through the invitation", invited)
	}
}
