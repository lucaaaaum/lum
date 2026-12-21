package uow

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	"lum/ent"
)

var errNoUnitOfWork = errors.New("no unit of work in context")

// Manager runs work inside a single database transaction, committing only when
// the work succeeds.
type Manager struct {
	db *sql.DB
}

func NewManager(db *sql.DB) *Manager {
	return &Manager{
		db: db,
	}
}

func (manager *Manager) Write(ctx context.Context, work func(context.Context) error) error {
	return run(ctx, manager.db, nil, work)
}

// Read runs work in a transaction marked read-only. SQLite does not enforce it,
// but the driver then opens it with a plain BEGIN rather than the write lock.
func (manager *Manager) Read(ctx context.Context, work func(context.Context) error) error {
	return run(ctx, manager.db, &sql.TxOptions{ReadOnly: true}, work)
}

// unit owns the *sql.Tx rather than an ent.Tx, so writes outside Ent can join
// the same transaction.
type unit struct {
	transaction  *sql.Tx
	client       *ent.Client
	compensators []func()
	followUps    []func()
}

func run(ctx context.Context, db *sql.DB, options *sql.TxOptions, work func(context.Context) error) (err error) {
	transaction, err := db.BeginTx(ctx, options)
	if err != nil {
		return err
	}
	current := &unit{
		transaction: transaction,
		client:      ent.NewClient(ent.Driver(transactionDriver{entsql.NewDriver(dialect.SQLite, entsql.Conn{ExecQuerier: transaction})})),
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			transaction.Rollback()
			current.compensate()
			panic(recovered)
		}
		if err != nil {
			transaction.Rollback()
			current.compensate()
		}
	}()
	if err = work(context.WithValue(ctx, unitKey{}, current)); err != nil {
		return err
	}
	if err = transaction.Commit(); err != nil {
		return err
	}
	for _, followUp := range current.followUps {
		followUp()
	}
	return nil
}

// transactionDriver runs Ent on a transaction that is already open: the
// transactions Ent opens for multi-statement writes join it instead.
type transactionDriver struct {
	*entsql.Driver
}

func (driver transactionDriver) Tx(context.Context) (dialect.Tx, error) {
	return dialect.NopTx(driver), nil
}

func (driver transactionDriver) Close() error {
	return nil
}

func (current *unit) compensate() {
	for _, compensator := range slices.Backward(current.compensators) {
		compensator()
	}
}

type unitKey struct{}

// Client returns the client bound to the transaction of the unit of work in ctx.
func Client(ctx context.Context) (*ent.Client, error) {
	current, err := unitFrom(ctx)
	if err != nil {
		return nil, err
	}
	return current.client, nil
}

// Transaction returns the transaction of the unit of work in ctx, for writes
// outside Ent that must commit or roll back with it, such as enqueueing a job.
func Transaction(ctx context.Context) (*sql.Tx, error) {
	current, err := unitFrom(ctx)
	if err != nil {
		return nil, err
	}
	return current.transaction, nil
}

func unitFrom(ctx context.Context) (*unit, error) {
	current, found := ctx.Value(unitKey{}).(*unit)
	if !found {
		return nil, errNoUnitOfWork
	}
	return current, nil
}

// OnRollback registers compensation for work done outside the database, such
// as a file written to storage, which the transaction cannot undo. It runs,
// newest first, when the unit of work in ctx does not commit.
func OnRollback(ctx context.Context, compensate func()) error {
	current, err := unitFrom(ctx)
	if err != nil {
		return err
	}
	current.compensators = append(current.compensators, compensate)
	return nil
}

// OnCommit registers work outside the database that must wait for the unit of
// work in ctx to commit, such as removing a file's old copy, which readers of
// the state before the commit may still open. It runs, in registration order,
// only after a successful commit.
func OnCommit(ctx context.Context, followUp func()) error {
	current, err := unitFrom(ctx)
	if err != nil {
		return err
	}
	current.followUps = append(current.followUps, followUp)
	return nil
}
