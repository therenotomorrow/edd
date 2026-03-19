package adapters

import (
	"context"
	"errors"

	"github.com/lib/pq"
	"github.com/therenotomorrow/edd/internal/api/booktickets/usecases"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/models/database"
	"github.com/therenotomorrow/ex"
)

type Storage struct {
	db sql.Database
}

func NewStorage(db sql.Database) *Storage {
	return &Storage{db: db}
}

func (s *Storage) SelectAvailableSeats(ctx context.Context, show *domain.Show) (int, error) {
	var seats int

	conn := s.db.Conn(ctx)
	err := conn.GetContext(ctx, &seats, `
		SELECT number_of_tickets FROM shows WHERE show_id = $1`,
		show.ID.Value(),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, usecases.ErrShowNotFound
	}

	return seats, ex.Unexpected(err)
}

func (s *Storage) SelectBookedSeats(ctx context.Context, show *domain.Show) (int, error) {
	var seats int

	conn := s.db.Conn(ctx)
	err := conn.GetContext(ctx, &seats, `
		SELECT coalesce(sum(number_of_tickets), 0) FROM bookings WHERE show_id = $1`,
		show.ID.Value(),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, usecases.ErrShowNotFound
	}

	return seats, ex.Unexpected(err)
}

func (s *Storage) InsertBooking(ctx context.Context, booking *domain.Booking) error {
	model := database.ToBooking(booking)

	conn := s.db.Conn(ctx)
	_, err := conn.NamedExecContext(ctx, `
		INSERT INTO bookings (booking_id, show_id, number_of_tickets, customer_email)
		VALUES (:booking_id, :show_id, :number_of_tickets, :customer_email);`,
		model,
	)

	pErr, ok := errors.AsType[*pq.Error](err)
	if ok && pErr.Code == "23505" { // postgresUniqueValueViolationErrorCode
		return usecases.ErrBookingAlreadyExists
	}

	return ex.Unexpected(err)
}
