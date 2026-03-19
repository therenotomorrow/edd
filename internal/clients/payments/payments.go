package payments

import (
	"context"
	"net/http"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/payments"
	"github.com/therenotomorrow/edd/internal/clients"
)

const (
	serviceName = "payments"
)

type Client struct {
	engine payments.ClientWithResponsesInterface
}

func New(engine payments.ClientWithResponsesInterface) *Client {
	return &Client{engine: engine}
}

func (cli *Client) RefundTicket(ctx context.Context, request *clients.RefundTicketRequest) error {
	log := clients.LogFromContext(ctx, serviceName, "RefundTicket")

	resp, err := cli.engine.PutRefundsWithResponse(ctx, payments.PaymentRefundRequest{
		PaymentReference: request.TicketID.Value(),
		Reason:           request.Reason,
		DeduplicationId:  &request.IdempotencyKey,
	})
	if err != nil {
		log.Error("request error", "error", err)

		return clients.ErrInvalidRequest.Because(err)
	}

	switch resp.StatusCode() {
	case http.StatusOK, http.StatusCreated:
		return nil
	default:
		log.Error("response error", "status", resp.StatusCode(), "response", string(resp.Body))

		return clients.ErrInvalidResponse
	}
}
