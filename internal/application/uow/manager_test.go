package uow

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"

	"lum/ent"
	_ "lum/ent/runtime"
)

func openDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	if err := client.Schema.Create(context.Background()); err != nil {
		t.Fatal(err)
	}
	return db
}

func createUser(ctx context.Context, username string) error {
	client, err := Client(ctx)
	if err != nil {
		return err
	}
	_, err = client.User.Create().SetUsername(username).Save(ctx)
	return err
}

func countUsers(t *testing.T, manager *Manager) int {
	t.Helper()
	var count int
	err := manager.Read(context.Background(), func(ctx context.Context) error {
		client, err := Client(ctx)
		if err != nil {
			return err
		}
		count, err = client.User.Query().Count(ctx)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return count
}

func TestWriteCommitsWhenTheWorkSucceeds(t *testing.T) {
	manager := NewManager(openDatabase(t))
	compensated := false

	err := manager.Write(context.Background(), func(ctx context.Context) error {
		if err := OnRollback(ctx, func() { compensated = true }); err != nil {
			return err
		}
		return createUser(ctx, "machado")
	})

	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if got := countUsers(t, manager); got != 1 {
		t.Errorf("users after commit = %d, want 1", got)
	}
	if compensated {
		t.Error("compensation ran although the unit committed")
	}
}

func TestWriteRollsBackAndCompensatesWhenTheWorkFails(t *testing.T) {
	manager := NewManager(openDatabase(t))
	failure := errors.New("failure")
	var compensations []string

	err := manager.Write(context.Background(), func(ctx context.Context) error {
		if err := createUser(ctx, "machado"); err != nil {
			return err
		}
		OnRollback(ctx, func() { compensations = append(compensations, "first") })
		OnRollback(ctx, func() { compensations = append(compensations, "second") })
		return failure
	})

	if !errors.Is(err, failure) {
		t.Fatalf("Write() error = %v, want %v", err, failure)
	}
	if got := countUsers(t, manager); got != 0 {
		t.Errorf("users after rollback = %d, want 0", got)
	}
	if want := []string{"second", "first"}; !slices.Equal(compensations, want) {
		t.Errorf("compensations = %v, want %v", compensations, want)
	}
}

func TestWriteRollsBackAndCompensatesWhenTheWorkPanics(t *testing.T) {
	manager := NewManager(openDatabase(t))
	compensated := false

	func() {
		defer func() {
			if recover() == nil {
				t.Error("Write() did not propagate the panic")
			}
		}()
		manager.Write(context.Background(), func(ctx context.Context) error {
			if err := createUser(ctx, "machado"); err != nil {
				return err
			}
			OnRollback(ctx, func() { compensated = true })
			panic("failure")
		})
	}()

	if got := countUsers(t, manager); got != 0 {
		t.Errorf("users after panic = %d, want 0", got)
	}
	if !compensated {
		t.Error("compensation did not run after a panic")
	}
}

func TestEntTransactionsJoinTheUnitOfWork(t *testing.T) {
	manager := NewManager(openDatabase(t))
	failure := errors.New("failure")

	err := manager.Write(context.Background(), func(ctx context.Context) error {
		client, err := Client(ctx)
		if err != nil {
			return err
		}
		tx, err := client.Tx(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.User.Create().SetUsername("machado").Save(ctx); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		return failure
	})

	if !errors.Is(err, failure) {
		t.Fatalf("Write() error = %v, want %v", err, failure)
	}
	if got := countUsers(t, manager); got != 0 {
		t.Errorf("users after the unit failed = %d, want 0", got)
	}
}

func TestWritesOutsideEntJoinTheUnitOfWork(t *testing.T) {
	manager := NewManager(openDatabase(t))
	failure := errors.New("failure")

	err := manager.Write(context.Background(), func(ctx context.Context) error {
		transaction, err := Transaction(ctx)
		if err != nil {
			return err
		}
		if _, err := transaction.ExecContext(ctx, "INSERT INTO users (id, created_at, updated_at, username) VALUES (?, datetime(), datetime(), ?)", "0190f2a4-6b1c-7d3e-8f00-000000000001", "machado"); err != nil {
			return err
		}
		return failure
	})

	if !errors.Is(err, failure) {
		t.Fatalf("Write() error = %v, want %v", err, failure)
	}
	if got := countUsers(t, manager); got != 0 {
		t.Errorf("users after the unit failed = %d, want 0", got)
	}
}

func TestOutsideAUnitOfWork(t *testing.T) {
	if _, err := Client(context.Background()); !errors.Is(err, errNoUnitOfWork) {
		t.Errorf("Client() error = %v, want %v", err, errNoUnitOfWork)
	}
	if err := OnRollback(context.Background(), func() {}); !errors.Is(err, errNoUnitOfWork) {
		t.Errorf("OnRollback() error = %v, want %v", err, errNoUnitOfWork)
	}
	if err := OnCommit(context.Background(), func() {}); !errors.Is(err, errNoUnitOfWork) {
		t.Errorf("OnCommit() error = %v, want %v", err, errNoUnitOfWork)
	}
	if _, err := Transaction(context.Background()); !errors.Is(err, errNoUnitOfWork) {
		t.Errorf("Transaction() error = %v, want %v", err, errNoUnitOfWork)
	}
}

func TestFollowUpsRunInOrderOnlyAfterACommit(t *testing.T) {
	manager := NewManager(openDatabase(t))
	var followUps []string
	usersWhenFollowedUp := -1

	err := manager.Write(context.Background(), func(ctx context.Context) error {
		if err := createUser(ctx, "machado"); err != nil {
			return err
		}
		OnCommit(ctx, func() {
			followUps = append(followUps, "first")
			usersWhenFollowedUp = countUsers(t, manager)
		})
		OnCommit(ctx, func() { followUps = append(followUps, "second") })
		return nil
	})

	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if want := []string{"first", "second"}; !slices.Equal(followUps, want) {
		t.Errorf("follow-ups = %v, want %v", followUps, want)
	}
	if usersWhenFollowedUp != 1 {
		t.Errorf("users seen by the follow-up = %d, want the committed 1", usersWhenFollowedUp)
	}
}

func TestFollowUpsDoNotRunWhenTheWorkFails(t *testing.T) {
	manager := NewManager(openDatabase(t))
	followedUp := false

	manager.Write(context.Background(), func(ctx context.Context) error {
		OnCommit(ctx, func() { followedUp = true })
		return errors.New("failure")
	})

	if followedUp {
		t.Error("follow-up ran although the unit rolled back")
	}
}
