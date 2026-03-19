package adapters

import (
	"context"
	"errors"

	"github.com/therenotomorrow/edd/internal/api/ops/bookingsid/usecases"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/models/database"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/ex"
)

type Storage struct {
	db sql.Database
}

func NewStorage(db sql.Database) *Storage {
	return &Storage{db: db}
}

func (s *Storage) SelectReadBookingByID(ctx context.Context, bid uuid.UUID) (*read.Booking, error) {
	var model database.ReadBooking

	conn := s.db.Conn(ctx)
	err := conn.GetContext(ctx, &model, `
		SELECT payload, booking_id 
		FROM read_model_ops_bookings WHERE booking_id = $1`,
		bid.Value(),
	)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, usecases.ErrReadBookingNotFound
	case err != nil:
		return nil, ex.Unexpected(err)
	}

	booking, err := model.ToRead()

	return booking, ex.Conv(err)
}
