package adapters

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/models/database"
	"github.com/therenotomorrow/edd/pkg/conv"
	"github.com/therenotomorrow/ex"
)

type Storage struct {
	db sql.Database
}

func NewStorage(db sql.Database) *Storage {
	return &Storage{db: db}
}

func (s *Storage) SelectTickets(ctx context.Context) ([]*domain.Ticket, error) {
	var models []database.Ticket

	conn := s.db.Conn(ctx)

	err := conn.SelectContext(ctx, &models, `
		SELECT ticket_id, status, price_amount, price_currency, customer_email FROM tickets WHERE deleted_at IS NULL;`,
	)

	return conv.Map(models, func(model database.Ticket) *domain.Ticket {
		return model.ToDomain()
	}), ex.Unexpected(err)
}
