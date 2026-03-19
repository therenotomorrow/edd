package refundticket

import (
	"context"

	"github.com/therenotomorrow/edd/internal/clients"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/commands"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/commander/ports"
)

type Command struct {
	storage  ports.Storage
	bus      pubsub.EventBus
	receipts clients.Receipts
	payments clients.Payments
}

func New(storage ports.Storage, receipts clients.Receipts, payments clients.Payments, bus pubsub.EventBus) *Command {
	return &Command{storage: storage, receipts: receipts, payments: payments, bus: bus}
}

func (cmd *Command) RefundTicket(ctx context.Context, command *commands.RefundTicket) error {
	idk := command.Header.IdempotencyKey
	tid := command.TicketID
	log := services.CommandLogFromContext(ctx, "RefundTicket", command)

	_, err := cmd.storage.SelectTicketByID(ctx, tid)
	if err != nil {
		log.Error("cannot find ticket", "error", err)

		return commands.ErrHandleCommand.Because(err)
	}

	const reason = "ticket refunded"

	err = cmd.receipts.RefundReceipt(ctx, &clients.RefundReceiptRequest{
		IdempotencyKey: idk,
		TicketID:       tid,
		Reason:         reason,
	})
	if err != nil {
		log.Error("cannot refund receipt", "error", err)

		return commands.ErrHandleCommand.Because(err)
	}

	err = cmd.payments.RefundTicket(ctx, &clients.RefundTicketRequest{
		IdempotencyKey: idk,
		TicketID:       tid,
		Reason:         reason,
	})
	if err != nil {
		log.Error("cannot refund ticket", "error", err)

		return commands.ErrHandleCommand.Because(err)
	}

	event := &eventsV1.TicketRefunded_v1{
		PublicEvent: events.PublicEvent{},
		TicketID:    tid,
		Header:      messages.NewIdempotentHeader(idk),
	}

	err = cmd.bus.Publish(ctx, event)
	if err != nil {
		log.Error("cannot publish event", "event", event, "error", err)

		return commands.ErrHandleCommand.Because(events.ErrPublishEvent.Because(err))
	}

	return nil
}
