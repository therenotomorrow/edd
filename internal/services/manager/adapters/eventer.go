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

type Eventer struct {
	bus pubsub.EventBus
}

func NewEventer(bus pubsub.EventBus) *Eventer {
	return &Eventer{bus: bus}
}

func (e *Eventer) VIPBundleFinalized(ctx context.Context, success bool, bundle *domain.VIPBundle) error {
	log := services.LogFromContext(ctx, "manager", "VIPBundleFinalized")

	event := &eventsV1.VipBundleFinalized_v1{
		PublicEvent: events.PublicEvent{},
		Header:      messages.NewHeader(),
		VipBundleID: bundle.ID,
		Success:     success,
	}

	err := e.bus.Publish(ctx, event)
	if err != nil {
		log.Error("cannot publish event", "event", event, "success", success, "error", err)

		return events.ErrPublishEvent.Because(err)
	}

	return nil
}
