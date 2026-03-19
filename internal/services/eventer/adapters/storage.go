package adapters

import (
	"context"
	"errors"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/models/database"
	"github.com/therenotomorrow/edd/internal/services/eventer/events"
	"github.com/therenotomorrow/ex"
)

type Storage struct {
	db sql.Database
}

func NewStorage(db sql.Database) *Storage {
	return &Storage{db: db}
}

func (s *Storage) InsertTicket(ctx context.Context, ticket *domain.Ticket) error {
	model := database.ToTicket(ticket)

	conn := s.db.Conn(ctx)

	_, err := conn.NamedExecContext(ctx, `
		INSERT INTO tickets (ticket_id, status, price_amount, price_currency, customer_email, deleted_at) 
		VALUES (:ticket_id, :status, :price_amount, :price_currency, :customer_email, NULL) 
		ON CONFLICT DO NOTHING`,
		model,
	)

	return ex.Unexpected(err)
}

func (s *Storage) DeleteTicket(ctx context.Context, ticket *domain.Ticket) error {
	conn := s.db.Conn(ctx)

	res, err := conn.ExecContext(ctx, `
		UPDATE tickets SET deleted_at = now() WHERE ticket_id = $1`,
		ticket.ID.Value(),
	)
	if err != nil {
		return ex.Unexpected(err)
	}

	affected, err := res.RowsAffected()

	switch {
	case err != nil:
		return ex.Unexpected(err)
	case affected == 0:
		return events.ErrTicketNotFound
	}

	return nil
}

func (s *Storage) SelectShowByID(ctx context.Context, sid uuid.UUID) (*domain.Show, error) {
	var model database.Show

	conn := s.db.Conn(ctx)
	err := conn.GetContext(ctx, &model, `
		SELECT show_id, dead_nation_id, number_of_tickets, start_time, title, venue FROM shows WHERE show_id = $1;`,
		sid.Value(),
	)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, events.ErrShowNotFound
	case err != nil:
		return nil, ex.Unexpected(err)
	}

	return model.ToDomain(), nil
}
