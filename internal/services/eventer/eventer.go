package eventer

import (
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/therenotomorrow/edd/internal/clients"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/services/eventer/adapters"
	"github.com/therenotomorrow/edd/internal/services/eventer/events/bookingcanceled"
	"github.com/therenotomorrow/edd/internal/services/eventer/events/bookingconfirmed"
	"github.com/therenotomorrow/edd/internal/services/eventer/events/bookingmade"
	"github.com/therenotomorrow/ex"
)

type (
	bookingCanceled  = bookingcanceled.Event
	bookingConfirmed = bookingconfirmed.Event
	bookingMade      = bookingmade.Event
)

type Eventer struct {
	*bookingCanceled
	*bookingConfirmed
	*bookingMade
}

func New(
	db sql.Database,
	bus pubsub.EventBus,
	files clients.Files,
	receipts clients.Receipts,
	spreadsheet clients.Spreadsheet,
	deadNation clients.DeadNation,
) *Eventer {
	storage := adapters.NewStorage(db)

	return &Eventer{
		bookingCanceled:  bookingcanceled.New(storage, spreadsheet),
		bookingConfirmed: bookingconfirmed.New(bus, storage, files, receipts, spreadsheet),
		bookingMade:      bookingmade.New(storage, deadNation),
	}
}

func (e *Eventer) Register(processor *cqrs.EventProcessor) error {
	err := processor.AddHandlers(
		cqrs.NewEventHandler("BookPlace", e.BookPlace),
		cqrs.NewEventHandler("AddToPrintReport", e.AddToPrintReport),
		cqrs.NewEventHandler("AddToRefundReport", e.AddToRefundReport),
		cqrs.NewEventHandler("IssueReceipt", e.IssueReceipt),
		cqrs.NewEventHandler("PrintTicket", e.PrintTicket),
		cqrs.NewEventHandler("SaveTicket", e.SaveTicket),
		cqrs.NewEventHandler("RemoveTicket", e.RemoveTicket),
	)

	return ex.Unexpected(err)
}
