package eventsV1

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/cash"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/events"
)

//goland:noinspection GoSnakeCaseUsage
type TicketBookingConfirmed_v1 struct {
	events.PublicEvent

	Price     cash.Money      `json:"price"`
	BookingID uuid.UUID       `json:"booking_id"`
	TicketID  uuid.UUID       `json:"ticket_id"`
	Customer  email.Email     `json:"customer"`
	Header    messages.Header `json:"header"`
}

func (e *TicketBookingConfirmed_v1) ToTicket() *domain.Ticket {
	booking := new(domain.Booking)
	booking.ID = e.BookingID

	return &domain.Ticket{
		Booking:  booking,
		Price:    e.Price,
		ID:       e.TicketID,
		Status:   domain.TicketStatusConfirmed,
		Customer: e.Customer,
		Date:     e.Header.PublishedAt,
	}
}

//goland:noinspection GoSnakeCaseUsage
type TicketBookingCanceled_v1 struct {
	events.PublicEvent

	Price    cash.Money      `json:"price"`
	TicketID uuid.UUID       `json:"ticket_id"`
	Customer email.Email     `json:"customer"`
	Header   messages.Header `json:"header"`
}

func (e *TicketBookingCanceled_v1) ToTicket() *domain.Ticket {
	return &domain.Ticket{
		Booking:  nil,
		Price:    e.Price,
		ID:       e.TicketID,
		Status:   domain.TicketStatusCanceled,
		Customer: e.Customer,
		Date:     e.Header.PublishedAt,
	}
}

//goland:noinspection GoSnakeCaseUsage
type TicketPrinted_v1 struct {
	events.PublicEvent

	TicketID uuid.UUID       `json:"ticket_id"`
	Filename string          `json:"filename"`
	Header   messages.Header `json:"header"`
}

//goland:noinspection GoSnakeCaseUsage
type BookingMade_v1 struct {
	events.PublicEvent

	BookingID     uuid.UUID       `json:"booking_id"`
	Customer      email.Email     `json:"customer"`
	ShowID        uuid.UUID       `json:"show_id"`
	Header        messages.Header `json:"header"`
	TicketsAmount int             `json:"tickets_amount"`
}

func (e *BookingMade_v1) ToBooking() *domain.Booking {
	show := new(domain.Show)
	show.ID = e.ShowID

	return &domain.Booking{
		BookedAt:      e.Header.PublishedAt,
		Show:          show,
		ID:            e.BookingID,
		Customer:      e.Customer,
		TicketsAmount: e.TicketsAmount,
	}
}

//goland:noinspection GoSnakeCaseUsage
type TicketReceiptIssued_v1 struct {
	events.PublicEvent

	IssuedAt      time.Time       `json:"issued_at"`
	TicketID      uuid.UUID       `json:"ticket_id"`
	ReceiptNumber string          `json:"receipt_number"`
	Header        messages.Header `json:"header"`
}

//goland:noinspection GoSnakeCaseUsage
type TicketRefunded_v1 struct {
	events.PublicEvent

	TicketID uuid.UUID       `json:"ticket_id"`
	Header   messages.Header `json:"header"`
}

type InternalOpsReadModelUpdated struct {
	events.PrivateEvent

	BookingID uuid.UUID       `json:"booking_id"`
	Header    messages.Header `json:"header"`
}

//goland:noinspection GoSnakeCaseUsage
type VipBundleInitialized_v1 struct {
	events.PublicEvent

	VipBundleID uuid.UUID       `json:"vip_bundle_id"`
	Header      messages.Header `json:"header"`
}

//goland:noinspection GoSnakeCaseUsage
type BookingFailed_v1 struct {
	events.PublicEvent

	BookingID     uuid.UUID       `json:"booking_id"`
	FailureReason string          `json:"failure_reason"`
	Header        messages.Header `json:"header"`
}

//goland:noinspection GoSnakeCaseUsage
type VipBundleFinalized_v1 struct {
	events.PublicEvent

	VipBundleID uuid.UUID       `json:"vip_bundle_id"`
	Header      messages.Header `json:"header"`
	Success     bool            `json:"success"`
}

//goland:noinspection GoSnakeCaseUsage
type FlightBooked_v1 struct {
	events.PublicEvent

	FlightID    uuid.UUID       `json:"flight_id"`
	ReferenceID uuid.UUID       `json:"reference_id"`
	TicketIDs   []uuid.UUID     `json:"flight_tickets_ids"`
	Header      messages.Header `json:"header"`
}

func (f *FlightBooked_v1) ToFlight() *domain.Flight {
	return &domain.Flight{
		ID:       f.FlightID,
		Type:     domain.FlightTypeUnknown,
		BookedAt: f.Header.PublishedAt,
		Tickets:  f.TicketIDs,
	}
}

//goland:noinspection GoSnakeCaseUsage
type FlightBookingFailed_v1 struct {
	events.PublicEvent

	FlightID      uuid.UUID       `json:"flight_id"`
	FailureReason string          `json:"failure_reason"`
	ReferenceID   uuid.UUID       `json:"reference_id"`
	Header        messages.Header `json:"header"`
}

//goland:noinspection GoSnakeCaseUsage
type TaxiBooked_v1 struct {
	events.PublicEvent

	TaxiID      uuid.UUID       `json:"taxi_id"`
	ReferenceID uuid.UUID       `json:"reference_id"`
	Header      messages.Header `json:"header"`
}

func (e *TaxiBooked_v1) ToTaxi() *domain.Taxi {
	return &domain.Taxi{
		BookedAt: e.Header.PublishedAt,
		ID:       e.TaxiID,
	}
}

//goland:noinspection GoSnakeCaseUsage
type TaxiBookingFailed_v1 struct {
	events.PublicEvent

	FailureReason string          `json:"failure_reason"`
	ReferenceID   uuid.UUID       `json:"reference_id"`
	Header        messages.Header `json:"header"`
}
