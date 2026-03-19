package adapters

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/edd/internal/services"
)

type Eventer struct {
	bus pubsub.EventBus
}

func NewEventer(bus pubsub.EventBus) *Eventer {
	return &Eventer{bus: bus}
}

func (e *Eventer) UpdateMade(ctx context.Context, booking *read.Booking) error {
	log := services.LogFromContext(ctx, "readmodels", "UpdateMade")

	event := eventsV1.InternalOpsReadModelUpdated{
		PrivateEvent: events.PrivateEvent{},
		Header:       messages.NewHeader(),
		BookingID:    uuid.Conv(booking.BookingID),
	}

	err := e.bus.Publish(ctx, event)
	if err != nil {
		log.Error("cannot publish event", "event", event, "error", err)

		return events.ErrPublishEvent.Because(err)
	}

	return nil
}
