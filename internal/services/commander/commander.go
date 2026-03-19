package commander

import (
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	bookticketsadapters "github.com/therenotomorrow/edd/internal/api/booktickets/adapters"
	"github.com/therenotomorrow/edd/internal/clients"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/services/commander/adapters"
	"github.com/therenotomorrow/edd/internal/services/commander/commands/bookflight"
	"github.com/therenotomorrow/edd/internal/services/commander/commands/booktaxi"
	"github.com/therenotomorrow/edd/internal/services/commander/commands/booktickets"
	"github.com/therenotomorrow/edd/internal/services/commander/commands/cancelflight"
	"github.com/therenotomorrow/edd/internal/services/commander/commands/refundticket"
	"github.com/therenotomorrow/ex"
)

type (
	bookFlight   = bookflight.Command
	bookTaxi     = booktaxi.Command
	bookTickets  = booktickets.Command
	cancelFlight = cancelflight.Command
	refundTicket = refundticket.Command
)

type Commander struct {
	*bookFlight
	*bookTaxi
	*bookTickets
	*cancelFlight
	*refundTicket
}

func New(
	db sql.Database,
	uow sql.UnitOfWork,
	bus pubsub.EventBus,
	box pubsub.Outbox,
	transport clients.Transport,
	receipts clients.Receipts,
	payments clients.Payments,
) *Commander {
	return &Commander{
		bookFlight: bookflight.New(bus, transport),
		bookTaxi:   booktaxi.New(bus, transport),
		bookTickets: booktickets.New(
			bus,
			uow,
			bookticketsadapters.NewOutbox(box),
			bookticketsadapters.NewStorage(db),
		),
		cancelFlight: cancelflight.New(transport),
		refundTicket: refundticket.New(
			adapters.NewStorage(db),
			receipts,
			payments,
			bus,
		),
	}
}

func (c *Commander) Register(processor *cqrs.CommandProcessor) error {
	err := processor.AddHandlers(
		cqrs.NewCommandHandler("RefundTicket", c.RefundTicket),
		cqrs.NewCommandHandler("BookTickets", c.BookTickets),
		cqrs.NewCommandHandler("BookFlight", c.BookFlight),
		cqrs.NewCommandHandler("BookTaxi", c.BookTaxi),
		cqrs.NewCommandHandler("CancelFlight", c.CancelFlight),
	)

	return ex.Unexpected(err)
}
