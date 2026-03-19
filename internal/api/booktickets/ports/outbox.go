package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
)

type Outbox interface {
	BookingMade(ctx context.Context, booking *domain.Booking) error
}
