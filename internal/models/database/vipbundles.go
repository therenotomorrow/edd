package database

import (
	"encoding/json"
	"time"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/pkg/conv"
	"github.com/therenotomorrow/ex"
)

type vipBundlePayload struct {
	BookedAt                *time.Time `json:"booked_at"`
	InboundFlightBookedAt   *time.Time `json:"inbound_flight_booked_at"`
	ReturnFlightBookedAt    *time.Time `json:"return_flight_booked_at"`
	TaxiBookedAt            *time.Time `json:"taxi_booked_at"`
	CustomerEmail           string     `json:"customer_email"`
	ShowID                  string     `json:"show_id"`
	State                   string     `json:"state"`
	InboundFlightID         string     `json:"inbound_flight_id"`
	ReturnFlightID          string     `json:"return_flight_id"`
	TaxiID                  string     `json:"taxi_id"`
	Passengers              []string   `json:"passengers"`
	TicketIDs               []string   `json:"ticket_ids"`
	InboundFlightTicketsIDs []string   `json:"inbound_flight_tickets_ids"`
	ReturnFlightTicketsIDs  []string   `json:"return_flight_tickets_ids"`
	NumberOfTickets         int        `json:"number_of_tickets"`
}

type VIPBundle struct {
	VipBundleID string          `db:"vip_bundle_id"`
	BookingID   string          `db:"booking_id"`
	Payload     json.RawMessage `db:"payload"`
}

func (b *VIPBundle) ToDomain() (*domain.VIPBundle, error) {
	var payload vipBundlePayload

	err := json.Unmarshal(b.Payload, &payload)
	if err != nil {
		return nil, ex.Unknown(err)
	}

	booking := domain.NewBookingByID(b.BookingID)
	booking.Customer = email.Conv(payload.CustomerEmail)
	booking.TicketsAmount = payload.NumberOfTickets
	booking.Show = domain.NewShowByID(payload.ShowID)
	booking.BookedAt = conv.ZeroIfNil(payload.BookedAt)

	inboundFlight := domain.NewFlightByID(payload.InboundFlightID, domain.FlightTypeInbound)
	inboundFlight.Tickets = conv.Map(payload.InboundFlightTicketsIDs, uuid.Conv)
	inboundFlight.BookedAt = conv.ZeroIfNil(payload.BookedAt)

	returnFlight := domain.NewFlightByID(payload.ReturnFlightID, domain.FlightTypeReturn)
	returnFlight.Tickets = conv.Map(payload.ReturnFlightTicketsIDs, uuid.Conv)
	returnFlight.BookedAt = conv.ZeroIfNil(payload.ReturnFlightBookedAt)

	taxi := domain.NewTaxiByID(payload.TaxiID)
	taxi.BookedAt = conv.ZeroIfNil(payload.TaxiBookedAt)

	return &domain.VIPBundle{
		ID:      uuid.Conv(b.VipBundleID),
		Booking: booking,
		Tickets: conv.Map(payload.TicketIDs, func(item string) *domain.Ticket {
			ticket := domain.NewTicketByID(item)
			ticket.Booking = booking

			return ticket
		}),
		Passengers:    conv.Map(payload.Passengers, domain.NewPassenger),
		InboundFlight: inboundFlight,
		ReturnFlight:  returnFlight,
		Taxi:          taxi,
		State:         domain.NewVIPBundleState(payload.State),
	}, nil
}

func ToVIPBundle(bundle *domain.VIPBundle) (*VIPBundle, error) {
	payload, err := json.Marshal(vipBundlePayload{
		CustomerEmail:   bundle.Booking.Customer.Value(),
		NumberOfTickets: bundle.Booking.TicketsAmount,
		TicketIDs: conv.Map(bundle.Tickets, func(ticket *domain.Ticket) string {
			return ticket.ID.Value()
		}),
		ShowID:   bundle.Booking.Show.ID.Value(),
		State:    bundle.State.String(),
		BookedAt: conv.NilIfZero(bundle.Booking.BookedAt),
		Passengers: conv.Map(bundle.Passengers, func(passenger *domain.Passenger) string {
			return passenger.Name
		}),
		InboundFlightID:       bundle.InboundFlight.ID.Value(),
		InboundFlightBookedAt: conv.NilIfZero(bundle.InboundFlight.BookedAt),
		InboundFlightTicketsIDs: conv.Map(bundle.InboundFlight.Tickets, func(ticket uuid.UUID) string {
			return ticket.Value()
		}),
		ReturnFlightID:       bundle.ReturnFlight.ID.Value(),
		ReturnFlightBookedAt: conv.NilIfZero(bundle.ReturnFlight.BookedAt),
		ReturnFlightTicketsIDs: conv.Map(bundle.ReturnFlight.Tickets, func(ticket uuid.UUID) string {
			return ticket.Value()
		}),
		TaxiBookedAt: conv.NilIfZero(bundle.Taxi.BookedAt),
		TaxiID:       bundle.Taxi.ID.Value(),
	})

	return &VIPBundle{
		VipBundleID: bundle.ID.Value(),
		BookingID:   bundle.Booking.ID.Value(),
		Payload:     payload,
	}, ex.Unknown(err)
}
