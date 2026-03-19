package bundleinitialized

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/manager/ports"
)

type Commander interface {
	BookTickets(ctx context.Context, booking *domain.Booking) error
}

type Event struct {
	commander Commander
	storage   ports.Storage
}

func New(commander Commander, storage ports.Storage) *Event {
	return &Event{commander: commander, storage: storage}
}

func (e *Event) OnVIPBundleInitialized(ctx context.Context, event *eventsV1.VipBundleInitialized_v1) error {
	log := services.EventLogFromContext(ctx, "OnVIPBundleInitialized", event)

	bundle, err := e.storage.SelectVIPBundleByBundleID(ctx, event.VipBundleID)
	if err != nil {
		log.Error("cannot find bundle", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	err = e.commander.BookTickets(ctx, bundle.Booking)
	if err != nil {
		log.Error("cannot book tickets", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	return nil
}
