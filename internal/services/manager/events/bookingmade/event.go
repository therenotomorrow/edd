package bookingmade

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/manager/ports"
	"github.com/therenotomorrow/ex"
)

type Commander interface {
	BookFlight(ctx context.Context, flight *domain.Flight, bundle *domain.VIPBundle) error
}

type Event struct {
	commander Commander
	storage   ports.Storage
	uow       ports.UnitOfWork
}

func New(commander Commander, storage ports.Storage, uow ports.UnitOfWork) *Event {
	return &Event{commander: commander, storage: storage, uow: uow}
}

func (e *Event) OnBookingMade(ctx context.Context, event *eventsV1.BookingMade_v1) error {
	var (
		err     error
		bundle  *domain.VIPBundle
		booking = event.ToBooking()
		log     = services.EventLogFromContext(ctx, "OnBookingMade", event)
	)

	err = e.uow.Do(ctx, func(ctx context.Context) error {
		bundle, err = e.storage.SelectVIPBundleByBookingID(ctx, booking.ID)
		if err != nil {
			log.Error("cannot find bundle", "error", err)

			return events.ErrHandleEvent.Because(err)
		}

		bundle.Booking = booking

		err = e.storage.UpdateVIPBundle(ctx, bundle)
		if err != nil {
			log.Error("cannot update bundle", "error", err)

			return events.ErrHandleEvent.Because(err)
		}

		return nil
	})
	if err != nil {
		return ex.Conv(err)
	}

	err = e.commander.BookFlight(ctx, bundle.InboundFlight, bundle)
	if err != nil {
		log.Error("cannot book flight", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	return nil
}
