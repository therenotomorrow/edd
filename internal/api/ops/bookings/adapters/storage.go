package adapters

import (
	"context"

	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/models/database"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/edd/pkg/conv"
	"github.com/therenotomorrow/ex"
)

type Storage struct {
	db sql.Database
}

func NewStorage(db sql.Database) *Storage {
	return &Storage{db: db}
}

func (s *Storage) SelectReadBookings(ctx context.Context) ([]*read.Booking, error) {
	var models []database.ReadBooking

	conn := s.db.Conn(ctx)

	err := conn.SelectContext(ctx, &models, `
		SELECT payload, booking_id FROM read_model_ops_bookings;`,
	)
	if err != nil {
		return nil, ex.Unexpected(err)
	}

	return conv.MapErr(models, func(item database.ReadBooking) (*read.Booking, error) {
		booking, err := item.ToRead()

		return booking, ex.Conv(err)
	})
}
