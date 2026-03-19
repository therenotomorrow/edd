package clients

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain/cash"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/ex"
)

type RefundTicketRequest struct {
	IdempotencyKey string
	TicketID       uuid.UUID
	Reason         string
}

type BookTicketsRequest struct {
	BookingID     uuid.UUID
	DeadNationID  uuid.UUID
	Customer      email.Email
	TicketsAmount int
}

type IssueReceiptRequest struct {
	IdempotencyKey string
	TicketID       uuid.UUID
	Price          cash.Money
}

type IssueReceiptResponse struct {
	IssuedAt      time.Time
	ReceiptNumber string
}

type RefundReceiptRequest struct {
	IdempotencyKey string
	TicketID       uuid.UUID
	Reason         string
}

type SaveFileRequest struct {
	Filename string
	Content  string
}

type BookFlightRequest struct {
	Customer       email.Email
	FlightID       uuid.UUID
	ReferenceID    uuid.UUID
	IdempotencyKey string
	Passengers     []string
}

type BookFlightResponse struct {
	TicketIDs []uuid.UUID
}

const (
	ErrBookFlightTicketsNotAvailable ex.Error = "flight tickets not available"
)

type BookTaxiRequest struct {
	Customer       email.Email
	IdempotencyKey string
	ReferenceID    uuid.UUID
	Passengers     []string
}

type BookTaxiResponse struct {
	BookingID uuid.UUID
}

type CancelFlightRequest struct {
	TicketID uuid.UUID
}
