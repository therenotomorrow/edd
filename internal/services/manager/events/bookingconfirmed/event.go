package bookingconfirmed

import (
	"context"

	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/manager/ports"
	"github.com/therenotomorrow/ex"
)

type Event struct {
	storage ports.Storage
	uow     ports.UnitOfWork
}

func New(storage ports.Storage, uow ports.UnitOfWork) *Event {
	return &Event{storage: storage, uow: uow}
}

func (e *Event) OnTicketBookingConfirmed(ctx context.Context, event *eventsV1.TicketBookingConfirmed_v1) error {
	log := services.EventLogFromContext(ctx, "OnTicketBookingConfirmed", event)
	ticket := event.ToTicket()

	err := e.uow.Do(ctx, func(ctx context.Context) error {
		bundle, err := e.storage.SelectVIPBundleByBookingID(ctx, ticket.Booking.ID)
		if err != nil {
			log.Error("cannot find bundle", "error", err)

			return events.ErrHandleEvent.Because(err)
		}

		for _, t := range bundle.Tickets {
			if t.Equal(ticket) {
				return nil
			}
		}

		bundle.Tickets = append(bundle.Tickets, ticket)

		err = e.storage.UpdateVIPBundle(ctx, bundle)
		if err != nil {
			log.Error("cannot update bundle", "error", err)

			return events.ErrHandleEvent.Because(err)
		}

		return nil
	})

	return ex.Conv(err)
}
