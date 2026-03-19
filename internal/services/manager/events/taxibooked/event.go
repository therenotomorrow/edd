package taxibooked

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/manager/ports"
	"github.com/therenotomorrow/ex"
)

type Event struct {
	eventer ports.Eventer
	storage ports.Storage
	uow     ports.UnitOfWork
}

func New(eventer ports.Eventer, storage ports.Storage, uow ports.UnitOfWork) *Event {
	return &Event{eventer: eventer, storage: storage, uow: uow}
}

func (e *Event) OnTaxiBooked(ctx context.Context, event *eventsV1.TaxiBooked_v1) error {
	var (
		err    error
		bundle *domain.VIPBundle
		taxi   = event.ToTaxi()
		log    = services.EventLogFromContext(ctx, "OnTaxiBooked", event)
	)

	err = e.uow.Do(ctx, func(ctx context.Context) error {
		bundle, err = e.storage.SelectVIPBundleByBookingID(ctx, event.ReferenceID)
		if err != nil {
			log.Error("cannot find bundle", "error", err)

			return events.ErrHandleEvent.Because(err)
		}

		bundle.Taxi = taxi
		bundle.State = domain.VIPBundleStateDone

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

	err = e.eventer.VIPBundleFinalized(ctx, true, bundle)

	return ex.Conv(err)
}
