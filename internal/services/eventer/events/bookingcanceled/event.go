package bookingcanceled

import (
	"context"

	"github.com/therenotomorrow/edd/internal/clients"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/eventer/ports"
)

type Event struct {
	storage     ports.Storage
	spreadsheet clients.Spreadsheet
}

func New(storage ports.Storage, spreadsheet clients.Spreadsheet) *Event {
	return &Event{storage: storage, spreadsheet: spreadsheet}
}

func (e *Event) AddToRefundReport(ctx context.Context, event *eventsV1.TicketBookingCanceled_v1) error {
	log := services.EventLogFromContext(ctx, "AddToRefundReport", event)
	ticket := event.ToTicket()

	err := e.spreadsheet.AppendTicketToRefund(ctx,
		[]string{
			ticket.ID.Value(),
			ticket.Customer.Value(),
			ticket.Price.Amount,
			ticket.Price.Currency.String(),
		},
	)
	if err != nil {
		log.Error("cannot append ticket to refund", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	return nil
}

func (e *Event) RemoveTicket(ctx context.Context, event *eventsV1.TicketBookingCanceled_v1) error {
	log := services.EventLogFromContext(ctx, "RemoveTicket", event)
	ticket := event.ToTicket()

	err := e.storage.DeleteTicket(ctx, ticket)
	if err != nil {
		log.Error("cannot delete ticket", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	return nil
}
