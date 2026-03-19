package cancelflights

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/commands"
	"github.com/therenotomorrow/edd/internal/services"
)

type Command struct {
	bus pubsub.CommandBus
}

func New(bus pubsub.CommandBus) *Command {
	return &Command{bus: bus}
}

func (cmd *Command) CancelFlights(ctx context.Context, bundle *domain.VIPBundle) error {
	log := services.LogFromContext(ctx, "manager", "CancelFlights")
	flights := []*domain.Flight{bundle.InboundFlight, bundle.ReturnFlight}

	for _, flight := range flights {
		if !flight.IsBooked() {
			continue
		}

		command := commands.CancelFlightTickets{
			FlightTicketIDs: flight.Tickets,
			Header:          messages.NewHeader(),
		}

		err := cmd.bus.Send(ctx, command)
		if err != nil {
			log.Error("cannot send command", "command", command, "error", err)

			return commands.ErrSendCommand.Because(err)
		}
	}

	return nil
}
