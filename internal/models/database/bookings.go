package database

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

type Booking struct {
	BookingID       string `db:"booking_id"`
	ShowID          string `db:"show_id"`
	CustomerEmail   string `db:"customer_email"`
	NumberOfTickets int    `db:"number_of_tickets"`
}

func (b *Booking) ToDomain() *domain.Booking {
	return &domain.Booking{
		Show:          domain.NewShowByID(b.ShowID),
		ID:            uuid.Conv(b.BookingID),
		Customer:      email.Conv(b.CustomerEmail),
		BookedAt:      time.Time{},
		TicketsAmount: b.NumberOfTickets,
	}
}

func ToBooking(booking *domain.Booking) *Booking {
	return &Booking{
		BookingID:       booking.ID.Value(),
		ShowID:          booking.Show.ID.Value(),
		NumberOfTickets: booking.TicketsAmount,
		CustomerEmail:   booking.Customer.Value(),
	}
}
