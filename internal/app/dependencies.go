package app

import (
	"errors"

	"github.com/therenotomorrow/edd/internal/clients"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/infrastructure/broker"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/ex"
)

type Dependencies struct {
	sql.Database
	broker.Broker
	uuid.Generator
	email.Validator
	clients.Payments
	clients.DeadNation
	clients.Receipts
	clients.Files
	clients.Spreadsheet
	clients.Transport
}

func (d *Dependencies) Close() {
	err := errors.Join(
		d.Database.Close(),
		d.Broker.Close(),
	)
	ex.Skip(err)
}
