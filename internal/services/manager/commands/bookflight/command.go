package bookflight

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/commands"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/pkg/conv"
)

type Command struct {
	bus pubsub.CommandBus
}

func New(bus pubsub.CommandBus) *Command {
	return &Command{bus: bus}
}

func (cmd *Command) BookFlight(ctx context.Context, flight *domain.Flight, bundle *domain.VIPBundle) error {
	log := services.LogFromContext(ctx, "manager", "BookFlight")

	command := &commands.BookFlight{
		Customer: bundle.Booking.Customer,
		FlightID: flight.ID,
		Passengers: conv.Map(bundle.Passengers, func(passenger *domain.Passenger) string {
			return passenger.Name
		}),
		ReferenceID: bundle.ID,
		Header:      messages.NewHeader(),
	}

	err := cmd.bus.Send(ctx, command)
	if err != nil {
		log.Error("cannot send command", "command", command, "error", err)

		return commands.ErrSendCommand.Because(err)
	}

	return nil
}
