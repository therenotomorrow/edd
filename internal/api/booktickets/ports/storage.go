package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
)

type Storage interface {
	SelectAvailableSeats(ctx context.Context, show *domain.Show) (int, error)
	SelectBookedSeats(ctx context.Context, show *domain.Show) (int, error)
	InsertBooking(ctx context.Context, booking *domain.Booking) error
}
