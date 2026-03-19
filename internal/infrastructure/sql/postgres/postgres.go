package postgres

import (
	"context"
	sqllib "database/sql"

	trmsql "github.com/avito-tech/go-transaction-manager/drivers/sql/v2"
	trmsqlx "github.com/avito-tech/go-transaction-manager/drivers/sqlx/v2"
	trmman "github.com/avito-tech/go-transaction-manager/trm/v2/manager"
	trmcfg "github.com/avito-tech/go-transaction-manager/trm/v2/settings"
	"github.com/jmoiron/sqlx"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/ex"
)

type Postgres struct {
	*sqlx.DB

	trm *trmman.Manager
	ctx *trmsqlx.CtxGetter
}

func New(driver *sqlx.DB) (*Postgres, error) {
	trm, err := trmman.New(trmsqlx.NewDefaultFactory(driver))
	if err != nil {
		return nil, ex.Unexpected(err)
	}

	ctx := trmsqlx.DefaultCtxGetter

	return &Postgres{trm: trm, ctx: ctx, DB: driver}, nil
}

func Must(driver *sqlx.DB) *Postgres {
	postgres, err := New(driver)
	if err != nil {
		panic(err)
	}

	return postgres
}

func (p *Postgres) Tx(
	ctx context.Context,
	fn func(ctx context.Context) error,
	isolation ...sqllib.IsolationLevel,
) error {
	var err error

	if len(isolation) == 0 {
		err = p.trm.Do(ctx, fn)

		return ex.Conv(err)
	}

	settings := trmsql.MustSettings(trmcfg.Must(), trmsql.WithTxOptions(&sqllib.TxOptions{
		Isolation: isolation[0],
		ReadOnly:  false,
	}))

	err = p.trm.DoWithSettings(ctx, settings, fn)

	return ex.Conv(err)
}

func (p *Postgres) Conn(ctx context.Context) sql.DBTX {
	return p.ctx.DefaultTrOrDB(ctx, p.DB)
}
