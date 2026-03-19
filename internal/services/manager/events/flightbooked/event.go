package flightbooked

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
	BookTaxi(ctx context.Context, bundle *domain.VIPBundle) error
}

type Event struct {
	commander Commander
	storage   ports.Storage
	uow       ports.UnitOfWork
}

func New(commander Commander, storage ports.Storage, uow ports.UnitOfWork) *Event {
	return &Event{commander: commander, storage: storage, uow: uow}
}

func (e *Event) OnFlightBooked(ctx context.Context, event *eventsV1.FlightBooked_v1) error {
	var (
		err    error
		bundle *domain.VIPBundle
		flight = event.ToFlight()
		log    = services.EventLogFromContext(ctx, "OnFlightBooked", event)
	)

	err = e.uow.Do(ctx, func(ctx context.Context) error {
		bundle, err = e.storage.SelectVIPBundleByBundleID(ctx, event.ReferenceID)
		if err != nil {
			log.Error("cannot find bundle", "error", err)

			return events.ErrHandleEvent.Because(err)
		}

		determineFlight(bundle, flight)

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

	switch {
	case bundle.InboundFlight.IsBooked() && bundle.ReturnFlight.NotBooked():
		err = e.commander.BookFlight(ctx, bundle.ReturnFlight, bundle)
	case bundle.InboundFlight.IsBooked() && bundle.ReturnFlight.IsBooked():
		err = e.commander.BookTaxi(ctx, bundle)
	}

	if err != nil {
		log.Error("cannot book transport", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	return nil
}

func determineFlight(bundle *domain.VIPBundle, flight *domain.Flight) {
	if bundle.InboundFlight.Equal(flight) {
		flight.Type = domain.FlightTypeInbound
		bundle.InboundFlight = flight
	}

	if bundle.ReturnFlight.Equal(flight) {
		flight.Type = domain.FlightTypeReturn
		bundle.ReturnFlight = flight
	}
}
