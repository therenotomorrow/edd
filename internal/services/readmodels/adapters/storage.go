package adapters

import (
	"context"
	"errors"

	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/models/database"
	"github.com/therenotomorrow/edd/internal/models/read"
	rmEvents "github.com/therenotomorrow/edd/internal/services/readmodels/events"
	"github.com/therenotomorrow/ex"
)

type Storage struct {
	db sql.Database
}

func NewStorage(db sql.Database) *Storage {
	return &Storage{db: db}
}

func (s *Storage) InsertReadBooking(ctx context.Context, booking *read.Booking) error {
	model, err := database.ToReadBooking(booking)
	if err != nil {
		return ex.Conv(err)
	}

	conn := s.db.Conn(ctx)

	_, err = conn.NamedExecContext(ctx, `
		INSERT INTO read_model_ops_bookings (payload, booking_id)
		VALUES (:payload, :booking_id)
		ON CONFLICT DO NOTHING;`,
		model,
	)

	return ex.Unexpected(err)
}

func (s *Storage) UpdateReadBooking(ctx context.Context, booking *read.Booking) error {
	model, err := database.ToReadBooking(booking)
	if err != nil {
		return ex.Conv(err)
	}

	conn := s.db.Conn(ctx)

	_, err = conn.NamedExecContext(ctx, `
		INSERT INTO read_model_ops_bookings (payload, booking_id)
		VALUES (:payload, :booking_id)
		ON CONFLICT (booking_id) DO UPDATE SET payload = excluded.payload;`,
		model,
	)

	return ex.Unexpected(err)
}

func (s *Storage) SelectReadBookingByBookingID(ctx context.Context, bid uuid.UUID) (*read.Booking, error) {
	var model database.ReadBooking

	conn := s.db.Conn(ctx)
	err := conn.GetContext(ctx, &model, `
		SELECT payload, booking_id FROM read_model_ops_bookings WHERE booking_id = $1;`,
		bid.Value(),
	)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, rmEvents.ErrReadBookingNotFound
	case err != nil:
		return nil, ex.Unexpected(err)
	}

	booking, err := model.ToRead()

	return booking, ex.Conv(err)
}

func (s *Storage) SelectReadBookingByTicketID(ctx context.Context, tid uuid.UUID) (*read.Booking, error) {
	var model database.ReadBooking

	conn := s.db.Conn(ctx)
	err := conn.GetContext(ctx, &model, `
		SELECT payload, booking_id FROM read_model_ops_bookings WHERE payload::jsonb -> 'tickets' ? $1;`,
		tid.Value(),
	)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, rmEvents.ErrReadBookingNotFound
	case err != nil:
		return nil, ex.Unexpected(err)
	}

	booking, err := model.ToRead()

	return booking, ex.Conv(err)
}
