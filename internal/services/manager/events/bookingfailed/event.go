package bookingfailed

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

func (e *Event) OnBookingFailed(ctx context.Context, event *eventsV1.BookingFailed_v1) error {
	var (
		err    error
		bundle *domain.VIPBundle
		log    = services.EventLogFromContext(ctx, "OnBookingFailed", event)
	)

	err = e.uow.Do(ctx, func(ctx context.Context) error {
		bundle, err = e.storage.SelectVIPBundleByBookingID(ctx, event.BookingID)
		if err != nil {
			log.Error("cannot find bundle", "error", err)

			return events.ErrHandleEvent.Because(err)
		}

		bundle.State = domain.VIPBundleStateFailed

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

	err = e.eventer.VIPBundleFinalized(ctx, false, bundle)

	return ex.Conv(err)
}
