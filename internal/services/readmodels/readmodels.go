package readmodels

import (
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/services/readmodels/adapters"
	"github.com/therenotomorrow/edd/internal/services/readmodels/events/bookingconfirmed"
	"github.com/therenotomorrow/edd/internal/services/readmodels/events/bookingmade"
	"github.com/therenotomorrow/edd/internal/services/readmodels/events/receiptissued"
	"github.com/therenotomorrow/edd/internal/services/readmodels/events/ticketprinted"
	"github.com/therenotomorrow/edd/internal/services/readmodels/events/ticketrefunded"
	"github.com/therenotomorrow/ex"
)

type (
	bookingConfirmed = bookingconfirmed.Event
	bookingMade      = bookingmade.Event
	receiptIssued    = receiptissued.Event
	ticketPrinted    = ticketprinted.Event
	ticketRefunded   = ticketrefunded.Event
)

type ReadModels struct {
	*bookingConfirmed
	*bookingMade
	*receiptIssued
	*ticketPrinted
	*ticketRefunded
}

func New(db sql.Database, uow sql.UnitOfWork, bus pubsub.EventBus) *ReadModels {
	var (
		storage = adapters.NewStorage(db)
		eventer = adapters.NewEventer(bus)
	)

	return &ReadModels{
		bookingConfirmed: bookingconfirmed.New(storage, uow, eventer),
		bookingMade:      bookingmade.New(storage, eventer),
		receiptIssued:    receiptissued.New(storage, uow, eventer),
		ticketPrinted:    ticketprinted.New(storage, uow, eventer),
		ticketRefunded:   ticketrefunded.New(storage, uow, eventer),
	}
}

func (rm *ReadModels) Register(processor *cqrs.EventProcessor) error {
	err := processor.AddHandlers(
		cqrs.NewEventHandler("UpdateByBookingMade", rm.UpdateByBookingMade),
		cqrs.NewEventHandler("UpdateByTicketBookingConfirmed", rm.UpdateByTicketBookingConfirmed),
		cqrs.NewEventHandler("UpdateByTicketRefunded", rm.UpdateByTicketRefunded),
		cqrs.NewEventHandler("UpdateByTicketPrinted", rm.UpdateByTicketPrinted),
		cqrs.NewEventHandler("UpdateByTicketReceiptIssued", rm.UpdateByTicketReceiptIssued),
	)

	return ex.Unexpected(err)
}
