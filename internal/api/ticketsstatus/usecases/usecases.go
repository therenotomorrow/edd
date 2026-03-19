package usecases

import (
	"context"

	"github.com/therenotomorrow/edd/internal/api/ticketsstatus/ports"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/cash"
	"github.com/therenotomorrow/ex"
)

const (
	ErrInvalidTicketStatus ex.Error = "invalid ticket status"
)

type UseCases struct {
	eventer ports.Eventer
}

func New(eventer ports.Eventer) *UseCases {
	return &UseCases{eventer: eventer}
}

func (use *UseCases) ProcessTickets(ctx context.Context, tickets []*domain.Ticket) error {
	for _, ticket := range tickets {
		if ticket.Price.Currency.IsUnknown() {
			ticket.Price.Currency = cash.CurrencyUSD
		}

		switch ticket.Status {
		case domain.TicketStatusConfirmed:
			err := use.eventer.BookingConfirmed(ctx, ticket)
			if err != nil {
				return ex.Conv(err)
			}

		case domain.TicketStatusCanceled:
			err := use.eventer.BookingCanceled(ctx, ticket)
			if err != nil {
				return ex.Conv(err)
			}

		case domain.TicketStatusUnknown:
			return ErrInvalidTicketStatus
		}
	}

	return nil
}
