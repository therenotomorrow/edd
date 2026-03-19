package migrator

import (
	"context"
	"encoding/json"
	"time"

	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV0 "github.com/therenotomorrow/edd/internal/messages/events/v0"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/migrator/adapters"
	"github.com/therenotomorrow/edd/internal/services/migrator/ports"
	"github.com/therenotomorrow/edd/internal/services/readmodels"
	"github.com/therenotomorrow/ex"
)

type Migrator struct {
	readModels *readmodels.ReadModels
	storage    ports.Storage
}

func New(db sql.Database, readModels *readmodels.ReadModels) *Migrator {
	return &Migrator{storage: adapters.NewStorage(db), readModels: readModels}
}

func (m *Migrator) Run(ctx context.Context) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	timer := time.NewTimer(time.Minute)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			return nil
		case <-ticker.C:
			done, err := m.Migrate(ctx)
			if done {
				return err
			}
		}
	}
}

func (m *Migrator) Migrate(ctx context.Context) (bool, error) {
	log := services.LogFromContext(ctx, "migrator", "Migrate")

	eventList, err := m.storage.SelectEvents(ctx)
	if err != nil {
		log.Error("cannot select events", "error", err)

		return true, ex.Conv(err)
	}

	if len(eventList) == 0 {
		log.Info("no events to migrate")

		return false, nil
	}

	for _, event := range eventList {
		err = m.migrate(ctx, event)
		if err != nil {
			log.Error("cannot migrate event", "error", err, "event", event)
		}
	}

	return true, nil
}

func (m *Migrator) migrate(ctx context.Context, event *read.Event) error {
	var err error

	switch event.Name {
	case "BookingMade_v0":
		err = m.migrateBookingMadeV0(ctx, event)

	case "TicketBookingConfirmed_v0":
		err = m.migrateTicketBookingConfirmedV0(ctx, event)

	case "TicketReceiptIssued_v0":
		err = m.migrateTicketReceiptIssuedV0(ctx, event)

	case "TicketPrinted_v0":
		err = m.migrateTicketPrintedV0(ctx, event)

	case "TicketRefunded_v0":
		err = m.migrateTicketRefundedV0(ctx, event)

	default:
		err = events.ErrUnknownEventType
	}

	return err
}

func (m *Migrator) migrateBookingMadeV0(ctx context.Context, event *read.Event) error {
	payload, err := unmarshalEvent[eventsV0.BookingMade_v0](event)
	if err != nil {
		return err
	}

	err = m.readModels.UpdateByBookingMade(ctx, &eventsV1.BookingMade_v1{
		PublicEvent:   events.PublicEvent{},
		BookingID:     payload.BookingID,
		Customer:      payload.CustomerEmail,
		ShowID:        payload.ShowID,
		Header:        payload.Header,
		TicketsAmount: payload.NumberOfTickets,
	})

	return ex.Conv(err)
}

func (m *Migrator) migrateTicketBookingConfirmedV0(ctx context.Context, event *read.Event) error {
	payload, err := unmarshalEvent[eventsV0.TicketBookingConfirmed_v0](event)
	if err != nil {
		return err
	}

	err = m.readModels.UpdateByTicketBookingConfirmed(ctx, &eventsV1.TicketBookingConfirmed_v1{
		PublicEvent: events.PublicEvent{},
		Price:       payload.Price,
		BookingID:   payload.BookingID,
		TicketID:    payload.TicketID,
		Customer:    payload.CustomerEmail,
		Header:      payload.Header,
	})

	return ex.Conv(err)
}

func (m *Migrator) migrateTicketReceiptIssuedV0(ctx context.Context, event *read.Event) error {
	payload, err := unmarshalEvent[eventsV0.TicketReceiptIssued_v0](event)
	if err != nil {
		return err
	}

	err = m.readModels.UpdateByTicketReceiptIssued(ctx, &eventsV1.TicketReceiptIssued_v1{
		PublicEvent:   events.PublicEvent{},
		IssuedAt:      payload.IssuedAt,
		TicketID:      payload.TicketID,
		ReceiptNumber: payload.ReceiptNumber,
		Header:        payload.Header,
	})

	return ex.Conv(err)
}

func (m *Migrator) migrateTicketPrintedV0(ctx context.Context, event *read.Event) error {
	payload, err := unmarshalEvent[eventsV0.TicketPrinted_v0](event)
	if err != nil {
		return err
	}

	err = m.readModels.UpdateByTicketPrinted(ctx, &eventsV1.TicketPrinted_v1{
		PublicEvent: events.PublicEvent{},
		TicketID:    payload.TicketID,
		Filename:    payload.FileName,
		Header:      payload.Header,
	})

	return ex.Conv(err)
}

func (m *Migrator) migrateTicketRefundedV0(ctx context.Context, event *read.Event) error {
	payload, err := unmarshalEvent[eventsV0.TicketRefunded_v0](event)
	if err != nil {
		return err
	}

	err = m.readModels.UpdateByTicketRefunded(ctx, &eventsV1.TicketRefunded_v1{
		PublicEvent: events.PublicEvent{},
		TicketID:    payload.TicketID,
		Header:      payload.Header,
	})

	return ex.Conv(err)
}

func unmarshalEvent[T any](rEvent *read.Event) (*T, error) {
	var event T

	err := json.Unmarshal(rEvent.Payload, &event)

	return &event, ex.Unknown(err)
}
