package transport

import (
	"context"
	"net/http"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/transportation"
	"github.com/therenotomorrow/edd/internal/clients"
	"github.com/therenotomorrow/edd/pkg/conv"
)

const (
	serviceName = "transport"
)

type Client struct {
	engine transportation.ClientWithResponsesInterface
}

func New(engine transportation.ClientWithResponsesInterface) *Client {
	return &Client{engine: engine}
}

func (cli *Client) BookFlight(
	ctx context.Context,
	request *clients.BookFlightRequest,
) (*clients.BookFlightResponse, error) {
	log := clients.LogFromContext(ctx, serviceName, "BookFlight")

	resp, err := cli.engine.PutFlightTicketsWithResponse(ctx, transportation.BookFlightTicketRequest{
		CustomerEmail:  request.Customer.Value(),
		FlightId:       conv.UUIDToGoogle(request.FlightID),
		PassengerNames: request.Passengers,
		ReferenceId:    request.ReferenceID.Value(),
		IdempotencyKey: request.IdempotencyKey,
	})
	if err != nil {
		log.Error("request error", "error", err)

		return nil, clients.ErrInvalidRequest.Because(err)
	}

	switch resp.StatusCode() {
	case http.StatusCreated:
		return &clients.BookFlightResponse{
			TicketIDs: conv.Map(resp.JSON201.TicketIds, conv.UUIDFromGoogle),
		}, nil
	case http.StatusConflict:
		return nil, clients.ErrBookFlightTicketsNotAvailable
	default:
		log.Error("response error", "status", resp.StatusCode(), "response", string(resp.Body))

		return nil, clients.ErrInvalidResponse
	}
}

func (cli *Client) BookTaxi(ctx context.Context, request *clients.BookTaxiRequest) (*clients.BookTaxiResponse, error) {
	log := clients.LogFromContext(ctx, serviceName, "BookTaxi")

	resp, err := cli.engine.PutTaxiBookingWithResponse(ctx, transportation.TaxiBookingRequest{
		CustomerEmail:      request.Customer.Value(),
		IdempotencyKey:     request.IdempotencyKey,
		NumberOfPassengers: len(request.Passengers),
		PassengerName:      request.Passengers[0],
		ReferenceId:        request.ReferenceID.Value(),
	})
	if err != nil {
		log.Error("request error", "error", err)

		return nil, clients.ErrInvalidRequest.Because(err)
	}

	switch resp.StatusCode() {
	case http.StatusCreated:
		return &clients.BookTaxiResponse{
			BookingID: conv.UUIDFromGoogle(resp.JSON201.BookingId),
		}, nil
	default:
		log.Error("response error", "status", resp.StatusCode(), "response", string(resp.Body))

		return nil, clients.ErrInvalidResponse
	}
}

func (cli *Client) CancelFlight(ctx context.Context, request *clients.CancelFlightRequest) error {
	log := clients.LogFromContext(ctx, serviceName, "CancelFlight")

	_, err := cli.engine.DeleteFlightTicketsTicketIdWithResponse(ctx, conv.UUIDToGoogle(request.TicketID))
	if err != nil {
		log.Error("request error", "error", err)

		return clients.ErrInvalidRequest.Because(err)
	}

	return nil
}
