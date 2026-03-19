package adapters

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
)

type Outbox struct {
	box pubsub.Outbox
}

func NewOutbox(box pubsub.Outbox) *Outbox {
	return &Outbox{box: box}
}

func (o *Outbox) VIPBundleInitialized(ctx context.Context, bundle *domain.VIPBundle) error {
	event := &eventsV1.VipBundleInitialized_v1{
		PublicEvent: events.PublicEvent{},
		Header:      messages.NewHeader(),
		VipBundleID: bundle.ID,
	}
	log := services.EventLogFromContext(ctx, "VIPBundleInitialized", event)

	err := o.box.Publish(ctx, event)
	if err != nil {
		log.Error("cannot publish event", "error", err)

		return events.ErrPublishEvent.Because(err)
	}

	return nil
}
