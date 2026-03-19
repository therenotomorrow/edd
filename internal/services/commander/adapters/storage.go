package adapters

import (
	"context"
	"errors"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/models/database"
	"github.com/therenotomorrow/edd/internal/services/commander/commands"
	"github.com/therenotomorrow/ex"
)

type Storage struct {
	db sql.Database
}

func NewStorage(db sql.Database) *Storage {
	return &Storage{db: db}
}

func (s *Storage) SelectTicketByID(ctx context.Context, tid uuid.UUID) (*domain.Ticket, error) {
	var model database.Ticket

	conn := s.db.Conn(ctx)
	err := conn.GetContext(ctx, &model, `
		SELECT ticket_id, status, price_amount, price_currency, customer_email FROM tickets WHERE ticket_id = $1;`,
		tid.Value(),
	)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, commands.ErrTicketNotFound
	case err != nil:
		return nil, ex.Unexpected(err)
	}

	return model.ToDomain(), nil
}
