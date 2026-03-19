package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

type Storage interface {
	SelectTicketByID(ctx context.Context, tid uuid.UUID) (*domain.Ticket, error)
}
