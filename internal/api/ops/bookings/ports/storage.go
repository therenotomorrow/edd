package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/models/read"
)

type Storage interface {
	SelectReadBookings(ctx context.Context) ([]*read.Booking, error)
}
