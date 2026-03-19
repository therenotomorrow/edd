package bookflight

import (
	"context"
	"errors"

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

func (cmd *Command) BookFlight(ctx context.Context, command *commands.BookFlight) error {
	idk := command.Header.IdempotencyKey
	log := services.CommandLogFromContext(ctx, "BookFlight", command)

	flight := command.ToFlight()
	resp, err := cmd.transport.BookFlight(ctx, &clients.BookFlightRequest{
		Customer:       command.Customer,
		FlightID:       flight.ID,
		Passengers:     command.Passengers,
		ReferenceID:    command.ReferenceID,
		IdempotencyKey: idk,
	})

	switch {
	case errors.Is(err, clients.ErrBookFlightTicketsNotAvailable):
		event := &eventsV1.FlightBookingFailed_v1{
			PublicEvent:   events.PublicEvent{},
			FlightID:      flight.ID,
			FailureReason: err.Error(),
			ReferenceID:   command.ReferenceID,
			Header:        messages.NewHeader(),
		}

		err = cmd.bus.Publish(ctx, event)
		if err != nil {
			log.Error("cannot publish event", "event", event, "error", err)

			return commands.ErrHandleCommand.Because(events.ErrPublishEvent.Because(err))
		}

		return nil
	case err != nil:
		log.Error("cannot book flight", "error", err)

		return commands.ErrHandleCommand.Because(err)
	}

	event := &eventsV1.FlightBooked_v1{
		PublicEvent: events.PublicEvent{},
		FlightID:    flight.ID,
		ReferenceID: command.ReferenceID,
		TicketIDs:   resp.TicketIDs,
		Header:      messages.NewHeader(),
	}

	err = cmd.bus.Publish(ctx, event)
	if err != nil {
		log.Error("cannot publish event", "event", event, "error", err)

		return commands.ErrHandleCommand.Because(events.ErrPublishEvent.Because(err))
	}

	return nil
}
