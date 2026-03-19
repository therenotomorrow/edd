package manager

import (
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/services/manager/adapters"
	"github.com/therenotomorrow/edd/internal/services/manager/commands/bookflight"
	"github.com/therenotomorrow/edd/internal/services/manager/commands/booktaxi"
	"github.com/therenotomorrow/edd/internal/services/manager/commands/booktickets"
	"github.com/therenotomorrow/edd/internal/services/manager/commands/cancelflights"
	"github.com/therenotomorrow/edd/internal/services/manager/commands/refundtickets"
	"github.com/therenotomorrow/edd/internal/services/manager/events/bookingconfirmed"
	"github.com/therenotomorrow/edd/internal/services/manager/events/bookingfailed"
	"github.com/therenotomorrow/edd/internal/services/manager/events/bookingmade"
	"github.com/therenotomorrow/edd/internal/services/manager/events/bundleinitialized"
	"github.com/therenotomorrow/edd/internal/services/manager/events/flightbooked"
	"github.com/therenotomorrow/edd/internal/services/manager/events/flightfailed"
	"github.com/therenotomorrow/edd/internal/services/manager/events/taxibooked"
	"github.com/therenotomorrow/edd/internal/services/manager/events/taxifailed"
	"github.com/therenotomorrow/ex"
)

type (
	bookFlight    = bookflight.Command
	bookTaxi      = booktaxi.Command
	bookTickets   = booktickets.Command
	cancelFlights = cancelflights.Command
	refundTickets = refundtickets.Command
)

type commands struct {
	*bookFlight
	*bookTaxi
	*bookTickets
	*cancelFlights
	*refundTickets
}

type (
	bookingConfirmed  = bookingconfirmed.Event
	bookingFailed     = bookingfailed.Event
	bookingMade       = bookingmade.Event
	bundleInitialized = bundleinitialized.Event
	flightBooked      = flightbooked.Event
	flightFailed      = flightfailed.Event
	taxiBooked        = taxibooked.Event
	taxiFailed        = taxifailed.Event
)

type events struct {
	*bookingConfirmed
	*bookingFailed
	*bookingMade
	*bundleInitialized
	*flightBooked
	*flightFailed
	*taxiBooked
	*taxiFailed
}

type Manager struct {
	commands commands
	events   events
}

func New(db sql.Database, uow sql.UnitOfWork, eventBus pubsub.EventBus, commandBus pubsub.CommandBus) *Manager {
	var (
		storage = adapters.NewStorage(db)
		eventer = adapters.NewEventer(eventBus)
		cmds    = commands{
			bookFlight:    bookflight.New(commandBus),
			bookTaxi:      booktaxi.New(commandBus),
			bookTickets:   booktickets.New(commandBus),
			cancelFlights: cancelflights.New(commandBus),
			refundTickets: refundtickets.New(commandBus),
		}
		eves = events{
			bundleInitialized: bundleinitialized.New(cmds, storage),
			bookingMade:       bookingmade.New(cmds, storage, uow),
			bookingConfirmed:  bookingconfirmed.New(storage, uow),
			bookingFailed:     bookingfailed.New(eventer, storage, uow),
			flightBooked:      flightbooked.New(cmds, storage, uow),
			taxiBooked:        taxibooked.New(eventer, storage, uow),
			flightFailed:      flightfailed.New(cmds, eventer, storage, uow),
			taxiFailed:        taxifailed.New(cmds, eventer, storage, uow),
		}
	)

	return &Manager{commands: cmds, events: eves}
}

func (m *Manager) Register(processor *cqrs.EventProcessor) error {
	err := processor.AddHandlers(
		cqrs.NewEventHandler("OnVIPBundleInitialized", m.events.OnVIPBundleInitialized),
		cqrs.NewEventHandler("OnBookingMade", m.events.OnBookingMade),
		cqrs.NewEventHandler("OnTicketBookingConfirmed", m.events.OnTicketBookingConfirmed),
		cqrs.NewEventHandler("OnBookingFailed", m.events.OnBookingFailed),
		cqrs.NewEventHandler("OnFlightBooked", m.events.OnFlightBooked),
		cqrs.NewEventHandler("OnFlightBookingFailed", m.events.OnFlightBookingFailed),
		cqrs.NewEventHandler("OnTaxiBooked", m.events.OnTaxiBooked),
		cqrs.NewEventHandler("OnTaxiBookingFailed", m.events.OnTaxiBookingFailed),
	)

	return ex.Unexpected(err)
}
