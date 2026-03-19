package booktaxi

import (
	"context"

	"github.com/therenotomorrow/edd/internal/clients"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/commands"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
)

type Command struct {
	bus       pubsub.EventBus
	transport clients.Transport
}

func New(bus pubsub.EventBus, transport clients.Transport) *Command {
	return &Command{bus: bus, transport: transport}
}

func (cmd *Command) BookTaxi(ctx context.Context, command *commands.BookTaxi) error {
	idk := command.Header.IdempotencyKey
	log := services.CommandLogFromContext(ctx, "BookTaxi", command)

	resp, err := cmd.transport.BookTaxi(ctx, &clients.BookTaxiRequest{
		Customer:       command.Customer,
		IdempotencyKey: idk,
		Passengers:     command.Passengers,
		ReferenceID:    command.ReferenceID,
	})

	var event any

	if err != nil {
		log.Error("cannot book taxi", "error", err)

		event = &eventsV1.TaxiBookingFailed_v1{
			PublicEvent:   events.PublicEvent{},
			FailureReason: err.Error(),
			ReferenceID:   command.ReferenceID,
			Header:        messages.NewHeader(),
		}
	} else {
		event = &eventsV1.TaxiBooked_v1{
			PublicEvent: events.PublicEvent{},
			TaxiID:      resp.BookingID,
			ReferenceID: command.ReferenceID,
			Header:      messages.NewHeader(),
		}
	}

	err = cmd.bus.Publish(ctx, event)
	if err != nil {
		log.Error("cannot publish event", "event", event, "error", err)

		return commands.ErrHandleCommand.Because(events.ErrPublishEvent.Because(err))
	}

	return nil
}
