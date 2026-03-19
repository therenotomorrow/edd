package adapters

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/commands"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/pkg/idempotent"
)

type Commander struct {
	bus pubsub.CommandBus
}

func NewCommander(bus pubsub.CommandBus) *Commander {
	return &Commander{bus: bus}
}

func (c *Commander) RefundTicket(ctx context.Context, ticket *domain.Ticket) error {
	idk := idempotent.FromContext(ctx)
	idk = messages.NewIdempotentKey(idk, ticket.ID.Value())
	command := &commands.RefundTicket{
		Header:   messages.NewIdempotentHeader(idk),
		TicketID: ticket.ID,
	}
	log := services.CommandLogFromContext(ctx, "RefundTicket", command)

	err := c.bus.Send(ctx, command)
	if err != nil {
		log.Error("cannot send command", "error", err)

		return commands.ErrSendCommand.Because(err)
	}

	return nil
}
