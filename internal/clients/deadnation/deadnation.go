package deadnation

import (
	"context"
	"net/http"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/dead_nation"
	"github.com/google/uuid"
	"github.com/therenotomorrow/edd/internal/clients"
)

const (
	serviceName = "deadnation"
)

type Client struct {
	engine dead_nation.ClientWithResponsesInterface
}

func New(engine dead_nation.ClientWithResponsesInterface) *Client {
	return &Client{engine: engine}
}

func (cli *Client) BookTickets(ctx context.Context, request *clients.BookTicketsRequest) error {
	log := clients.LogFromContext(ctx, serviceName, "BookTickets")

	resp, err := cli.engine.PostTicketBookingWithResponse(
		ctx,
		dead_nation.PostTicketBookingRequest{
			BookingId:       uuid.MustParse(request.BookingID.Value()),
			EventId:         uuid.MustParse(request.DeadNationID.Value()),
			NumberOfTickets: request.TicketsAmount,
			CustomerAddress: request.Customer.Value(),
		},
	)
	if err != nil {
		log.Error("request error", "error", err)

		return clients.ErrInvalidRequest.Because(err)
	}

	switch resp.StatusCode() {
	case http.StatusOK, http.StatusCreated:
		return nil // booking was created
	default:
		log.Error("response error", "status", resp.StatusCode(), "response", string(resp.Body))

		return clients.ErrInvalidResponse
	}
}
