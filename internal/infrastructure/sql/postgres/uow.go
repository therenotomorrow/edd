package postgres

import (
	"context"

	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/ex"
)

type UnitOfWork struct {
	db  sql.Database
	iso sql.IsolationLevel
}

func Serializable(db sql.Database) *UnitOfWork {
	return newUnitOfWork(db, sql.LevelSerializable)
}

func RepeatableRead(db sql.Database) *UnitOfWork {
	return newUnitOfWork(db, sql.LevelRepeatableRead)
}

func newUnitOfWork(db sql.Database, iso sql.IsolationLevel) *UnitOfWork {
	return &UnitOfWork{db: db, iso: iso}
}

func (u *UnitOfWork) Do(ctx context.Context, unit func(ctx context.Context) error) error {
	err := u.db.Tx(ctx, unit, u.iso)

	return ex.Conv(err)
}
