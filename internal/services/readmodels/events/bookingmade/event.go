package bookingmade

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
	eventer ports.Eventer
}

func New(storage ports.Storage, eventer ports.Eventer) *Event {
	return &Event{storage: storage, eventer: eventer}
}

func (e *Event) UpdateByBookingMade(ctx context.Context, event *eventsV1.BookingMade_v1) error {
	var (
		err      error
		rBooking *read.Booking
		booking  = event.ToBooking()
		log      = services.EventLogFromContext(ctx, "UpdateByBookingMade", event)
	)

	rBooking = new(read.Booking)
	rBooking.Tickets = make(map[string]read.Ticket)
	rBooking.BookingID = booking.ID.Value()
	rBooking.BookedAt = booking.BookedAt

	rBooking.Update()

	err = e.storage.InsertReadBooking(ctx, rBooking)
	if err != nil {
		log.Error("cannot insert read booking", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	err = e.eventer.UpdateMade(ctx, rBooking)

	return ex.Conv(err)
}
