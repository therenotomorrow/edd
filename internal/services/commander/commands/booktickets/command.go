package booktickets

import (
	"context"
	"errors"

	bookticketsports "github.com/therenotomorrow/edd/internal/api/booktickets/ports"
	booktickets "github.com/therenotomorrow/edd/internal/api/booktickets/usecases"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/commands"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/commander/ports"
)

type Command struct {
	bus   pubsub.EventBus
	cases *booktickets.UseCases
}

func New(
	bus pubsub.EventBus,
	uow ports.UnitOfWork,
	outbox bookticketsports.Outbox,
	storage bookticketsports.Storage,
) *Command {
	return &Command{bus: bus, cases: booktickets.New(storage, outbox, uow)}
}

func (cmd *Command) BookTickets(ctx context.Context, command *commands.BookTickets) error {
	log := services.CommandLogFromContext(ctx, "BookTickets", command)
	booking := command.ToBooking()

	booking, err := cmd.cases.BookTickets(ctx, booking)

	switch {
	case errors.Is(err, booktickets.ErrBookingAlreadyExists):
		log.Info("booking already exists")

		return nil
	case errors.Is(err, booktickets.ErrInvalidTicketsAmount) || errors.Is(err, booktickets.ErrNotEnoughSeatsAvailable):
		event := &eventsV1.BookingFailed_v1{
			PublicEvent:   events.PublicEvent{},
			BookingID:     booking.ID,
			FailureReason: err.Error(),
			Header:        messages.NewHeader(),
		}

		err = cmd.bus.Publish(ctx, event)
		if err != nil {
			log.Error("cannot publish event", "event", event, "error", err)

			return commands.ErrHandleCommand.Because(events.ErrPublishEvent.Because(err))
		}

		return nil
	case err != nil:
		log.Error("cannot book tickets", "error", err)

		return commands.ErrHandleCommand.Because(err)
	}

	return nil
}
