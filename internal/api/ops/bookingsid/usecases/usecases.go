package usecases

import (
	"context"

	"github.com/therenotomorrow/edd/internal/api/ops/bookingsid/ports"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/ex"
)

const (
	ErrReadBookingNotFound ex.Error = "read booking not found"
)

type UseCases struct {
	storage ports.Storage
}

func New(storage ports.Storage) *UseCases {
	return &UseCases{storage: storage}
}

func (use *UseCases) GetReadBooking(ctx context.Context, bid uuid.UUID) (*read.Booking, error) {
	booking, err := use.storage.SelectReadBookingByID(ctx, bid)

	return booking, ex.Conv(err)
}
