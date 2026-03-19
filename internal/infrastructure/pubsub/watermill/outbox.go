package watermill

import (
	"context"

	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages/events"
)

type Outbox struct {
	eventBus  EventBus
	forwarder pubsub.Forwarder
}

func NewOutbox(forwarder pubsub.Forwarder, eventBus EventBus) *Outbox {
	return &Outbox{forwarder: forwarder, eventBus: eventBus}
}

func (o *Outbox) Publish(ctx context.Context, event any) error {
	pub, err := o.forwarder(ctx)
	if err != nil {
		return events.ErrPublishEvent.Because(err)
	}

	bus, err := o.eventBus(pub)
	if err != nil {
		return events.ErrPublishEvent.Because(err)
	}

	err = bus.Publish(ctx, event)
	if err != nil {
		return events.ErrPublishEvent.Because(err)
	}

	return nil
}

func (o *Outbox) Outbox() bool {
	return true
}
