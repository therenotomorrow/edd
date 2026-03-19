package bookingconfirmed

import (
	"context"

	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/edd/internal/services"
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

func (e *Event) UpdateByTicketBookingConfirmed(ctx context.Context, event *eventsV1.TicketBookingConfirmed_v1) error {
	var (
		err      error
		rBooking *read.Booking
		ticket   = event.ToTicket()
		log      = services.EventLogFromContext(ctx, "UpdateByTicketBookingConfirmed", event)
	)

	err = e.uow.Do(ctx, func(ctx context.Context) error {
		rBooking, err = e.storage.SelectReadBookingByBookingID(ctx, ticket.Booking.ID)
		if err != nil {
			log.Error("cannot find read booking", "error", err)

			return events.ErrHandleEvent.Because(err)
		}

		var rTicket read.Ticket
		if saved, ok := rBooking.Tickets[ticket.ID.Value()]; ok {
			rTicket = saved
		}

		rTicket.PriceAmount = ticket.Price.Amount
		rTicket.PriceCurrency = ticket.Price.Currency.String()
		rTicket.CustomerEmail = ticket.Customer.Value()
		rTicket.ConfirmedAt = ticket.Date
		rBooking.Tickets[ticket.ID.Value()] = rTicket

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
