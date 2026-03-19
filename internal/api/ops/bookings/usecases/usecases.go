package usecases

import (
	"context"
	"time"

	"github.com/therenotomorrow/edd/internal/api/ops/bookings/ports"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/ex"
)

type UseCases struct {
	storage ports.Storage
}

func New(storage ports.Storage) *UseCases {
	return &UseCases{storage: storage}
}

type Filters struct {
	ReceiptIssueAt *time.Time
}

func (use *UseCases) ListReadBookings(ctx context.Context, filters Filters) ([]*read.Booking, error) {
	bookings, err := use.storage.SelectReadBookings(ctx)
	if err != nil {
		return nil, ex.Conv(err)
	}

	// sacrifice performance due simplicity
	if filters.ReceiptIssueAt == nil {
		return bookings, nil
	}

	filtered := make([]*read.Booking, 0)

	for _, booking := range bookings {
		for j := range booking.Tickets {
			if equalDates(booking.Tickets[j].ReceiptIssuedAt, *filters.ReceiptIssueAt) {
				filtered = append(filtered, booking)

				break
			}
		}
	}

	return filtered, nil
}

func equalDates(d1, d2 time.Time) bool {
	return d1.Format(time.DateOnly) == d2.Format(time.DateOnly)
}
