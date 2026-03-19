package sql

import (
	"context"
	"database/sql"
	"io"

	wsql "github.com/ThreeDotsLabs/watermill-sql/v3/pkg/sql"
)

type sqlContext interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	NamedExecContext(ctx context.Context, query string, arg any) (sql.Result, error)
	SelectContext(ctx context.Context, dest any, query string, args ...any) error
	GetContext(ctx context.Context, dest any, query string, args ...any) error
}

type txContext interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	Tx(ctx context.Context, fn func(ctx context.Context) error, isolation ...sql.IsolationLevel) error
}

type DBTX interface {
	wsql.ContextExecutor
	sqlContext
}

type Database interface {
	wsql.ContextExecutor
	io.Closer
	txContext
	Conn(ctx context.Context) DBTX
}

type IsolationLevel = sql.IsolationLevel

const (
	LevelSerializable   = sql.LevelSerializable
	LevelRepeatableRead = sql.LevelRepeatableRead
)

var ErrNoRows = sql.ErrNoRows

type UnitOfWork interface {
	Do(ctx context.Context, unit func(ctx context.Context) error) error
}
