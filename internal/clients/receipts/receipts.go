package receipts

import (
	"context"
	"net/http"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/receipts"
	"github.com/therenotomorrow/edd/internal/clients"
)

const (
	serviceName = "receipts"
)

type Client struct {
	engine receipts.ClientWithResponsesInterface
}

func New(engine receipts.ClientWithResponsesInterface) *Client {
	return &Client{engine: engine}
}

func (cli *Client) IssueReceipt(
	ctx context.Context,
	request *clients.IssueReceiptRequest,
) (*clients.IssueReceiptResponse, error) {
	log := clients.LogFromContext(ctx, serviceName, "IssueReceipt")

	resp, err := cli.engine.PutReceiptsWithResponse(ctx, receipts.CreateReceipt{
		IdempotencyKey: &request.IdempotencyKey,
		Price: receipts.Money{
			MoneyAmount:   request.Price.Amount,
			MoneyCurrency: request.Price.Currency.String(),
		},
		TicketId: request.TicketID.Value(),
	})
	if err != nil {
		log.Error("request error", "error", err)

		return nil, clients.ErrInvalidRequest.Because(err)
	}

	switch resp.StatusCode() {
	case http.StatusOK:
		return &clients.IssueReceiptResponse{
			ReceiptNumber: resp.JSON200.Number,
			IssuedAt:      resp.JSON200.IssuedAt,
		}, nil
	case http.StatusCreated:
		return &clients.IssueReceiptResponse{
			ReceiptNumber: resp.JSON201.Number,
			IssuedAt:      resp.JSON201.IssuedAt,
		}, nil
	default:
		log.Error("response error", "status", resp.StatusCode(), "response", string(resp.Body))

		return nil, clients.ErrInvalidResponse
	}
}

func (cli *Client) RefundReceipt(ctx context.Context, request *clients.RefundReceiptRequest) error {
	log := clients.LogFromContext(ctx, serviceName, "RefundReceipt")

	resp, err := cli.engine.PutVoidReceiptWithResponse(ctx, receipts.VoidReceiptRequest{
		TicketId:     request.TicketID.Value(),
		Reason:       request.Reason,
		IdempotentId: &request.IdempotencyKey,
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
