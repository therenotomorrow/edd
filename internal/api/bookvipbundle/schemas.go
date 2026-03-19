package bookvipbundleAPI

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api/bookvipbundle/usecases"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/pkg/conv"
	"github.com/therenotomorrow/ex"
)

type Payload struct {
	CustomerEmail   string   `json:"customer_email"`
	InboundFlightID string   `json:"inbound_flight_id"`
	ReturnFlightID  string   `json:"return_flight_id"`
	ShowID          string   `json:"show_id"`
	Passengers      []string `json:"passengers"`
	NumberOfTickets int      `json:"number_of_tickets"`
}

func UnmarshalPayload(etx echo.Context) (*domain.VIPBundle, error) {
	var body Payload

	err := etx.Bind(&body)
	if err != nil {
		return nil, err
	}

	showID, err := uuid.Parse(body.ShowID)
	if err != nil {
		return nil, ex.Conv(err)
	}

	mail, err := email.Parse(body.CustomerEmail)
	if err != nil {
		return nil, ex.Conv(err)
	}

	inboundFlightID, err := uuid.Parse(body.InboundFlightID)
	if err != nil {
		return nil, ex.Conv(err)
	}

	returnFlightID, err := uuid.Parse(body.ReturnFlightID)
	if err != nil {
		return nil, ex.Conv(err)
	}

	show := new(domain.Show)
	show.ID = showID

	booking := new(domain.Booking)
	booking.Customer = mail
	booking.TicketsAmount = body.NumberOfTickets

	booking.Show = show

	inboundFlight := new(domain.Flight)
	inboundFlight.ID = inboundFlightID
	inboundFlight.Type = domain.FlightTypeInbound

	returnFlight := new(domain.Flight)
	returnFlight.ID = returnFlightID
	returnFlight.Type = domain.FlightTypeReturn

	taxi := new(domain.Taxi)
	taxi.ID = uuid.Zero

	return &domain.VIPBundle{
		ID:            uuid.Zero,
		Booking:       booking,
		Tickets:       make([]*domain.Ticket, 0),
		Passengers:    conv.Map(body.Passengers, domain.NewPassenger),
		InboundFlight: inboundFlight,
		ReturnFlight:  returnFlight,
		Taxi:          taxi,
		State:         domain.VIPBundleStateUnknown,
	}, nil
}

type Response struct {
	BookingID   string `json:"booking_id"`
	VipBundleID string `json:"vip_bundle_id"`
}

func MarshalResponse(bundle *domain.VIPBundle) *Response {
	return &Response{
		BookingID:   bundle.Booking.ID.Value(),
		VipBundleID: bundle.ID.Value(),
	}
}

func Error(err error) *echo.HTTPError {
	if errors.Is(err, usecases.ErrInvalidTicketsAmount) {
		return echo.NewHTTPError(http.StatusBadRequest, err)
	}

	return echo.NewHTTPError(http.StatusInternalServerError, err)
}
