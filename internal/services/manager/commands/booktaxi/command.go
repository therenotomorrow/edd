package booktaxi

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

func (cmd *Command) BookTaxi(ctx context.Context, bundle *domain.VIPBundle) error {
	log := services.LogFromContext(ctx, "manager", "BookTaxi")

	command := &commands.BookTaxi{
		Customer: bundle.Booking.Customer,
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
