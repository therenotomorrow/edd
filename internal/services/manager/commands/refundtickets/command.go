package refundtickets

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/commands"
	"github.com/therenotomorrow/edd/internal/messages/events"
	"github.com/therenotomorrow/edd/internal/services"
	manCommands "github.com/therenotomorrow/edd/internal/services/manager/commands"
	"github.com/therenotomorrow/edd/pkg/idempotent"
)

type Command struct {
	bus pubsub.CommandBus
}

func New(bus pubsub.CommandBus) *Command {
	return &Command{bus: bus}
}

func (cmd *Command) RefundTickets(ctx context.Context, bundle *domain.VIPBundle) error {
	idk := idempotent.FromContext(ctx)
	log := services.LogFromContext(ctx, "manager", "RefundTickets")

	if !bundle.Booking.IsBooked() {
		return nil
	}

	if len(bundle.Tickets) < bundle.Booking.TicketsAmount {
		return events.ErrHandleEvent.Because(manCommands.ErrWaitingRefundTickets)
	}

	for _, ticket := range bundle.Tickets {
		idk = messages.NewIdempotentKey(idk, ticket.ID.Value())
		command := &commands.RefundTicket{
			Header:   messages.NewIdempotentHeader(idk),
			TicketID: ticket.ID,
		}

		err := cmd.bus.Send(ctx, command)
		if err != nil {
			log.Error("cannot send command", "command", command, "error", err)

			return commands.ErrSendCommand.Because(err)
		}
	}

	return nil
}
