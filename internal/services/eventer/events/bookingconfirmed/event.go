package bookingconfirmed

import (
	"context"

	"github.com/therenotomorrow/edd/internal/clients"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/events"
	eventsV1 "github.com/therenotomorrow/edd/internal/messages/events/v1"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/eventer/ports"
)

type Event struct {
	bus         pubsub.EventBus
	storage     ports.Storage
	files       clients.Files
	receipts    clients.Receipts
	spreadsheet clients.Spreadsheet
}

func New(
	bus pubsub.EventBus,
	storage ports.Storage,
	files clients.Files,
	receipts clients.Receipts,
	spreadsheet clients.Spreadsheet,
) *Event {
	return &Event{bus: bus, storage: storage, files: files, receipts: receipts, spreadsheet: spreadsheet}
}

func (e *Event) AddToPrintReport(ctx context.Context, event *eventsV1.TicketBookingConfirmed_v1) error {
	log := services.EventLogFromContext(ctx, "AddToPrintReport", event)
	ticket := event.ToTicket()

	err := e.spreadsheet.AppendTicketToPrint(ctx,
		[]string{
			ticket.ID.Value(),
			ticket.Customer.Value(),
			ticket.Price.Amount,
			ticket.Price.Currency.String(),
		},
	)
	if err != nil {
		log.Error("cannot append ticket to print", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	return nil
}

func (e *Event) IssueReceipt(ctx context.Context, event *eventsV1.TicketBookingConfirmed_v1) error {
	idk := event.Header.IdempotencyKey
	log := services.EventLogFromContext(ctx, "IssueReceipt", event)
	ticket := event.ToTicket()

	resp, err := e.receipts.IssueReceipt(ctx, &clients.IssueReceiptRequest{
		IdempotencyKey: idk,
		TicketID:       ticket.ID,
		Price:          ticket.Price,
	})
	if err != nil {
		log.Error("cannot issue receipt", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	nextEvent := &eventsV1.TicketReceiptIssued_v1{
		PublicEvent:   events.PublicEvent{},
		IssuedAt:      resp.IssuedAt,
		TicketID:      ticket.ID,
		ReceiptNumber: resp.ReceiptNumber,
		Header:        messages.NewHeader(),
	}

	err = e.bus.Publish(ctx, nextEvent)
	if err != nil {
		log.Error("cannot publish event", "event", nextEvent, "error", err)

		return events.ErrHandleEvent.Because(events.ErrPublishEvent.Because(err))
	}

	return nil
}

func (e *Event) PrintTicket(ctx context.Context, event *eventsV1.TicketBookingConfirmed_v1) error {
	log := services.EventLogFromContext(ctx, "PrintTicket", event)
	ticket := event.ToTicket()
	ticketFile := ticket.ID.Value() + "-ticket.html"
	ticketHTML := `
		<html>
			<head><title>Ticket</title></head>
			<body>
				<h1>Ticket #` + ticket.ID.Value() + `</h1>
				<p>Price: ` + ticket.Price.String() + `</p>	
			</body>
		</html>`

	err := e.files.SaveFile(ctx, &clients.SaveFileRequest{
		Filename: ticketFile,
		Content:  ticketHTML,
	})
	if err != nil {
		log.Error("cannot save file", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	nextEvent := &eventsV1.TicketPrinted_v1{
		PublicEvent: events.PublicEvent{},
		TicketID:    ticket.ID,
		Filename:    ticketFile,
		Header:      messages.NewHeader(),
	}

	err = e.bus.Publish(ctx, nextEvent)
	if err != nil {
		log.Error("cannot publish event", "event", nextEvent, "error", err)

		return events.ErrHandleEvent.Because(events.ErrPublishEvent.Because(err))
	}

	return nil
}

func (e *Event) SaveTicket(ctx context.Context, event *eventsV1.TicketBookingConfirmed_v1) error {
	log := services.EventLogFromContext(ctx, "SaveTicket", event)
	ticket := event.ToTicket()

	err := e.storage.InsertTicket(ctx, ticket)
	if err != nil {
		log.Error("cannot insert ticket", "error", err)

		return events.ErrHandleEvent.Because(err)
	}

	return nil
}
