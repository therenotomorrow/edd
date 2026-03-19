package eventsV0

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain/cash"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/messages"
)

//goland:noinspection GoSnakeCaseUsage
type BookingMade_v0 struct {
	CustomerEmail   email.Email     `json:"customer_email"`
	BookingID       uuid.UUID       `json:"booking_id"`
	ShowID          uuid.UUID       `json:"show_id"`
	Header          messages.Header `json:"header"`
	NumberOfTickets int             `json:"number_of_tickets"`
}

//goland:noinspection GoSnakeCaseUsage
type TicketBookingConfirmed_v0 struct {
	Price         cash.Money      `json:"price"`
	CustomerEmail email.Email     `json:"customer_email"`
	TicketID      uuid.UUID       `json:"ticket_id"`
	BookingID     uuid.UUID       `json:"booking_id"`
	Header        messages.Header `json:"header"`
}

//goland:noinspection GoSnakeCaseUsage
type TicketReceiptIssued_v0 struct {
	IssuedAt      time.Time       `json:"issued_at"`
	ReceiptNumber string          `json:"receipt_number"`
	TicketID      uuid.UUID       `json:"ticket_id"`
	Header        messages.Header `json:"header"`
}

//goland:noinspection GoSnakeCaseUsage
type TicketPrinted_v0 struct {
	FileName string          `json:"file_name"`
	TicketID uuid.UUID       `json:"ticket_id"`
	Header   messages.Header `json:"header"`
}

//goland:noinspection GoSnakeCaseUsage
type TicketRefunded_v0 struct {
	TicketID uuid.UUID       `json:"ticket_id"`
	Header   messages.Header `json:"header"`
}
