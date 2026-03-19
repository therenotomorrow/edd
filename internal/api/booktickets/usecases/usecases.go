package usecases

import (
	"context"

	"github.com/therenotomorrow/edd/internal/api/booktickets/ports"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/ex"
)

const (
	ErrInvalidTicketsAmount    ex.Error = "invalid tickets amount"
	ErrShowNotFound            ex.Error = "show not found"
	ErrBookingAlreadyExists    ex.Error = "booking already exists"
	ErrNotEnoughSeatsAvailable ex.Error = "not enough seats available"
)

type UseCases struct {
	storage ports.Storage
	outbox  ports.Outbox
	uow     ports.UnitOfWork
}

func New(storage ports.Storage, outbox ports.Outbox, uow ports.UnitOfWork) *UseCases {
	return &UseCases{storage: storage, outbox: outbox, uow: uow}
}

func (use *UseCases) BookTickets(ctx context.Context, booking *domain.Booking) (*domain.Booking, error) {
	if booking.TicketsAmount < 1 {
		return nil, ErrInvalidTicketsAmount
	}

	if booking.ID == uuid.Zero {
		booking.ID = uuid.New()
	}

	err := use.uow.Do(ctx, func(ctx context.Context) error {
		err := use.storage.InsertBooking(ctx, booking)
		if err != nil {
			return ex.Conv(err)
		}

		availableSeats, err := use.storage.SelectAvailableSeats(ctx, booking.Show)
		if err != nil {
			return ex.Conv(err)
		}

		bookedSeats, err := use.storage.SelectBookedSeats(ctx, booking.Show)
		if err != nil {
			return ex.Conv(err)
		}

		if availableSeats-bookedSeats < booking.TicketsAmount {
			return ErrNotEnoughSeatsAvailable
		}

		err = use.outbox.BookingMade(ctx, booking)

		return ex.Conv(err)
	})

	return booking, ex.Conv(err)
}
