package commands

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/ex"
)

const (
	ErrSendCommand   ex.Error = "cannot send command"
	ErrHandleCommand ex.Error = "cannot handle command"
)

type RefundTicket struct {
	TicketID uuid.UUID       `json:"ticket_id"`
	Header   messages.Header `json:"header"`
}

type BookTickets struct {
	BookingID     uuid.UUID       `json:"booking_id"`
	Customer      email.Email     `json:"customer"`
	ShowID        uuid.UUID       `json:"show_id"`
	Header        messages.Header `json:"header"`
	TicketsAmount int             `json:"tickets_amount"`
}

func (c *BookTickets) ToBooking() *domain.Booking {
	show := new(domain.Show)
	show.ID = c.ShowID

	return &domain.Booking{
		ID:            c.BookingID,
		BookedAt:      time.Time{},
		Customer:      c.Customer,
		TicketsAmount: c.TicketsAmount,
		Show:          show,
	}
}

type BookFlight struct {
	Customer    email.Email     `json:"customer"`
	FlightID    uuid.UUID       `json:"flight_id"`
	Passengers  []string        `json:"passengers"`
	ReferenceID uuid.UUID       `json:"reference_id"`
	Header      messages.Header `json:"header"`
}

func (c *BookFlight) ToFlight() *domain.Flight {
	return &domain.Flight{
		ID:       c.FlightID,
		Type:     domain.FlightTypeUnknown,
		BookedAt: time.Time{},
		Tickets:  make([]uuid.UUID, 0),
	}
}

type BookTaxi struct {
	Customer    email.Email     `json:"customer"`
	Passengers  []string        `json:"passengers"`
	ReferenceID uuid.UUID       `json:"reference_id"`
	Header      messages.Header `json:"header"`
}

type CancelFlightTickets struct {
	FlightTicketIDs []uuid.UUID     `json:"flight_ticket_ids"`
	Header          messages.Header `json:"header"`
}
