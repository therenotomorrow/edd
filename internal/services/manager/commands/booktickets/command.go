package booktickets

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

func (cmd *Command) BookTickets(ctx context.Context, booking *domain.Booking) error {
	log := services.LogFromContext(ctx, "manager", "BookTickets")

	command := &commands.BookTickets{
		Header:        messages.NewHeader(),
		BookingID:     booking.ID,
		Customer:      booking.Customer,
		TicketsAmount: booking.TicketsAmount,
		ShowID:        booking.Show.ID,
	}

	err := cmd.bus.Send(ctx, command)
	if err != nil {
		log.Error("cannot send command", "command", command, "error", err)

		return commands.ErrSendCommand.Because(err)
	}

	return nil
}
