package spreadsheet

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/spreadsheets"
	"github.com/therenotomorrow/edd/internal/clients"
)

const (
	serviceName = "spreadsheet"
)

type spreadsheet string

const (
	spreadsheetTicketsToPrint  spreadsheet = "tickets-to-print"
	spreadsheetTicketsToRefund spreadsheet = "tickets-to-refund"
)

type Client struct {
	engine spreadsheets.ClientWithResponsesInterface
}

func New(engine spreadsheets.ClientWithResponsesInterface) *Client {
	return &Client{engine: engine}
}

func (cli *Client) AppendTicketToPrint(ctx context.Context, row []string) error {
	log := clients.LogFromContext(ctx, serviceName, "AppendTicketToPrint")

	return cli.appendRowToSpreadsheet(ctx, spreadsheetTicketsToPrint, log, row)
}

func (cli *Client) AppendTicketToRefund(ctx context.Context, row []string) error {
	log := clients.LogFromContext(ctx, serviceName, "AppendTicketToRefund")

	return cli.appendRowToSpreadsheet(ctx, spreadsheetTicketsToRefund, log, row)
}

func (cli *Client) appendRowToSpreadsheet(ctx context.Context, name spreadsheet, log *slog.Logger, row []string) error {
	resp, err := cli.engine.PostSheetsSheetRowsWithResponse(ctx, string(name),
		spreadsheets.PostSheetsSheetRowsJSONRequestBody{
			Columns: row,
		},
	)
	if err != nil {
		log.Error("request error", "error", err)

		return clients.ErrInvalidRequest.Because(err)
	}

	switch resp.StatusCode() {
	case http.StatusOK:
		return nil
	default:
		log.Error("response error", "status", resp.StatusCode(), "response", string(resp.Body))

		return clients.ErrInvalidResponse
	}
}
