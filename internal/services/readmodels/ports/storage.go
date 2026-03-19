package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/models/read"
)

type Storage interface {
	InsertReadBooking(ctx context.Context, booking *read.Booking) error
	UpdateReadBooking(ctx context.Context, booking *read.Booking) error
	SelectReadBookingByBookingID(ctx context.Context, bid uuid.UUID) (*read.Booking, error)
	SelectReadBookingByTicketID(ctx context.Context, tid uuid.UUID) (*read.Booking, error)
}
