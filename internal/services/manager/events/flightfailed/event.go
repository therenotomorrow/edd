package flightfailed

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/manager/ports"
	"github.com/therenotomorrow/edd/pkg/idempotent"
	"github.com/therenotomorrow/ex"
)

type Commander interface {
	RefundTickets(ctx context.Context, bundle *domain.VIPBundle) error
	CancelFlights(ctx context.Context, bundle *domain.VIPBundle) error
}

type Event struct {
	commander Commander
	storage   ports.Storage
	eventer   ports.Eventer
	uow       ports.UnitOfWork
}

func New(commander Commander, eventer ports.Eventer, storage ports.Storage, uow ports.UnitOfWork) *Event {
	return &Event{commander: commander, eventer: eventer, storage: storage, uow: uow}
}

func (e *Event) OnFlightBookingFailed(ctx context.Context, event *eventsV1.FlightBookingFailed_v1) error {
	var (
		err    error
		bundle *domain.VIPBundle
		log    = services.EventLogFromContext(ctx, "OnFlightBookingFailed", event)
	)

	err = e.uow.Do(ctx, func(ctx context.Context) error {
		bundle, err = e.storage.SelectVIPBundleByBundleID(ctx, event.ReferenceID)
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

	idk := event.Header.IdempotencyKey
	ctx = idempotent.ToContext(ctx, idk)

	err = e.commander.RefundTickets(ctx, bundle)
	if err != nil {
		return events.ErrHandleEvent.Because(err)
	}

	err = e.commander.CancelFlights(ctx, bundle)
	if err != nil {
		return events.ErrHandleEvent.Because(err)
	}

	err = e.eventer.VIPBundleFinalized(ctx, false, bundle)

	return ex.Conv(err)
}
