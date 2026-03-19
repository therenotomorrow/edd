package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

type Storage interface {
	InsertTicket(ctx context.Context, ticket *domain.Ticket) error
	DeleteTicket(ctx context.Context, ticket *domain.Ticket) error
	SelectShowByID(ctx context.Context, sid uuid.UUID) (*domain.Show, error)
}
