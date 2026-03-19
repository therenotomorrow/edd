package receiptissued

import (
	"context"

	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/edd/internal/services"
	rmEvents "github.com/therenotomorrow/edd/internal/services/readmodels/events"
	"github.com/therenotomorrow/edd/internal/services/readmodels/ports"
	"github.com/therenotomorrow/ex"
)

type Event struct {
	storage ports.Storage
	uow     ports.UnitOfWork
	eventer ports.Eventer
}

func New(storage ports.Storage, uow ports.UnitOfWork, eventer ports.Eventer) *Event {
	return &Event{storage: storage, uow: uow, eventer: eventer}
}

func (e *Event) UpdateByTicketReceiptIssued(ctx context.Context, event *eventsV1.TicketReceiptIssued_v1) error {
	var (
		err      error
		rBooking *read.Booking
		log      = services.EventLogFromContext(ctx, "UpdateByTicketReceiptIssued", event)
	)

	err = e.uow.Do(ctx, func(ctx context.Context) error {
		rBooking, err = e.storage.SelectReadBookingByTicketID(ctx, event.TicketID)
		if err != nil {
			log.Error("cannot find read booking", "error", err)

			return events.ErrHandleEvent.Because(err)
		}

		rTicket, ok := rBooking.Tickets[event.TicketID.Value()]
		if !ok {
			log.Error("cannot find read ticket", "error", err)

			return rmEvents.ErrReadTicketNotFound
		}

		rTicket.ReceiptIssuedAt = event.IssuedAt
		rTicket.ReceiptNumber = event.ReceiptNumber
		rBooking.Tickets[event.TicketID.Value()] = rTicket

		rBooking.Update()

		err = e.storage.UpdateReadBooking(ctx, rBooking)
		if err != nil {
			log.Error("cannot update read booking", "error", err)

			return events.ErrHandleEvent.Because(err)
		}

		return nil
	})
	if err == nil {
		err = e.eventer.UpdateMade(ctx, rBooking)
	}

	return ex.Conv(err)
}
