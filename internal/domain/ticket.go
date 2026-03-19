package domain

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain/cash"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

const (
	TicketStatusUnknown TicketStatus = "unknown"

	TicketStatusConfirmed TicketStatus = "confirmed"
	TicketStatusCanceled  TicketStatus = "canceled"
)

var ticketStatuses = map[string]TicketStatus{
	"unknown":   TicketStatusUnknown,
	"confirmed": TicketStatusConfirmed,
	"canceled":  TicketStatusCanceled,
}

type TicketStatus string

func NewTicketStatus(raw string) TicketStatus {
	status, ok := ticketStatuses[raw]
	if !ok {
		return TicketStatusUnknown
	}

	return status
}

func (s TicketStatus) String() string {
	return string(s)
}

func (s TicketStatus) IsUnknown() bool {
	return s == TicketStatusUnknown
}

type Ticket struct {
	Date     time.Time
	Booking  *Booking
	Price    cash.Money
	ID       uuid.UUID
	Status   TicketStatus
	Customer email.Email
}

func NewTicketByID(id string) *Ticket {
	return &Ticket{
		Booking:  nil,
		Price:    cash.Zero,
		ID:       uuid.Conv(id),
		Status:   TicketStatusUnknown,
		Customer: email.Zero,
		Date:     time.Time{},
	}
}

func (t *Ticket) Equal(o *Ticket) bool {
	return t.ID.Equal(o.ID)
}
