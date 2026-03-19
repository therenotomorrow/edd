package bookingmade

import (
	"context"

	"github.com/therenotomorrow/edd/internal/clients"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/eventer/ports"
)

type Event struct {
	storage    ports.Storage
	deadNation clients.DeadNation
}

func New(storage ports.Storage, deadNation clients.DeadNation) *Event {
	return &Event{storage: storage, deadNation: deadNation}
}

func (e *Event) BookPlace(ctx context.Context, event *eventsV1.BookingMade_v1) error {
	log := services.EventLogFromContext(ctx, "BookPlace", event)
	booking := event.ToBooking()

	show, err := e.storage.SelectShowByID(ctx, booking.Show.ID)
	if err != nil {
		log.Error("cannot find show", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	err = e.deadNation.BookTickets(ctx, &clients.BookTicketsRequest{
		BookingID:     booking.ID,
		DeadNationID:  show.DeadNation.ID,
		TicketsAmount: booking.TicketsAmount,
		Customer:      booking.Customer,
	})
	if err != nil {
		log.Error("cannot book tickets", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	return nil
}
