package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/models/read"
)

type Storage interface {
	SelectReadBookingByID(ctx context.Context, bid uuid.UUID) (*read.Booking, error)
}
