package adapters

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/pkg/idempotent"
)

type Eventer struct {
	bus pubsub.EventBus
}

func NewEventer(bus pubsub.EventBus) *Eventer {
	return &Eventer{bus: bus}
}

func (e *Eventer) BookingConfirmed(ctx context.Context, ticket *domain.Ticket) error {
	idk := idempotent.FromContext(ctx)
	idk = messages.NewIdempotentKey(idk, ticket.ID.Value())
	event := &eventsV1.TicketBookingConfirmed_v1{
		PublicEvent: events.PublicEvent{},
		Header:      messages.NewIdempotentHeader(idk),
		BookingID:   ticket.Booking.ID,
		TicketID:    ticket.ID,
		Customer:    ticket.Customer,
		Price:       ticket.Price,
	}
	log := services.EventLogFromContext(ctx, "BookingConfirmed", event)

	err := e.bus.Publish(ctx, event)
	if err != nil {
		log.Error("cannot publish event", "error", err)

		return events.ErrPublishEvent.Because(err)
	}

	return nil
}

func (e *Eventer) BookingCanceled(ctx context.Context, ticket *domain.Ticket) error {
	idk := idempotent.FromContext(ctx)
	idk = messages.NewIdempotentKey(idk, ticket.ID.Value())
	event := &eventsV1.TicketBookingCanceled_v1{
		PublicEvent: events.PublicEvent{},
		Header:      messages.NewIdempotentHeader(idk),
		TicketID:    ticket.ID,
		Customer:    ticket.Customer,
		Price:       ticket.Price,
	}
	log := services.EventLogFromContext(ctx, "BookingCanceled", event)

	err := e.bus.Publish(ctx, event)
	if err != nil {
		log.Error("cannot publish event", "error", err)

		return events.ErrPublishEvent.Because(err)
	}

	return nil
}
