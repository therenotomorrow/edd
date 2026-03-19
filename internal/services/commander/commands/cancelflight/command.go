package cancelflight

import (
	"context"

	"github.com/therenotomorrow/edd/internal/clients"
	"github.com/therenotomorrow/edd/internal/messages/commands"
	"github.com/therenotomorrow/edd/internal/services"
)

type Command struct {
	transport clients.Transport
}

func New(transport clients.Transport) *Command {
	return &Command{transport: transport}
}

func (cmd *Command) CancelFlight(ctx context.Context, command *commands.CancelFlightTickets) error {
	log := services.CommandLogFromContext(ctx, "CancelFlight", command)

	for _, ticket := range command.FlightTicketIDs {
		err := cmd.transport.CancelFlight(ctx, &clients.CancelFlightRequest{TicketID: ticket})
		if err != nil {
			log.Error("cannot cancel flight", "error", err)

			return commands.ErrHandleCommand.Because(err)
		}
	}

	return nil
}
