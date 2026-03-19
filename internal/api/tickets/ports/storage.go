package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
)

type Storage interface {
	SelectTickets(ctx context.Context) ([]*domain.Ticket, error)
}
