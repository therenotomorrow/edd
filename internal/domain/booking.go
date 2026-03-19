package domain

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

type Booking struct {
	BookedAt      time.Time
	Show          *Show
	ID            uuid.UUID
	Customer      email.Email
	TicketsAmount int
}

func NewBookingByID(id string) *Booking {
	return &Booking{
		BookedAt:      time.Time{},
		Show:          nil,
		ID:            uuid.Conv(id),
		Customer:      email.Zero,
		TicketsAmount: 0,
	}
}

func (b *Booking) IsBooked() bool {
	return !b.BookedAt.IsZero()
}
