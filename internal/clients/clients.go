package clients

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients"
	"github.com/therenotomorrow/ex"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const (
	ErrInvalidConfig   ex.Error = "invalid config"
	ErrMissingAddress  ex.Error = "missing address"
	ErrInvalidRequest  ex.Error = "invalid request"
	ErrInvalidResponse ex.Error = "invalid response"
)

type Option func(c *Config)

func WithRequestEditor(editor clients.RequestEditorFn) Option {
	return func(c *Config) {
		c.editor = editor
	}
}

type Config struct {
	editor  clients.RequestEditorFn
	Address string
}

func (c Config) Validate() error {
	if c.Address == "" {
		return ErrMissingAddress
	}

	return nil
}

func New(config Config, options ...Option) (*clients.Clients, error) {
	err := config.Validate()
	if err != nil {
		return nil, ErrInvalidConfig.Because(err)
	}

	for _, option := range options {
		option(&config)
	}

	doer := &http.Client{
		Transport: otelhttp.NewTransport(
			http.DefaultTransport,
			otelhttp.WithSpanNameFormatter(func(operation string, r *http.Request) string {
				return fmt.Sprintf("HTTP %s %s %s", r.Method, r.URL.String(), operation)
			}),
		),
		CheckRedirect: nil,
		Jar:           nil,
		Timeout:       time.Minute,
	}

	apis, err := clients.NewClientsWithHttpClient(config.Address, config.editor, doer)
	if err != nil {
		return nil, ErrInvalidConfig.Because(err)
	}

	return apis, nil
}

func Must(config Config, option ...Option) *clients.Clients {
	cli, err := New(config, option...)
	if err != nil {
		panic(err)
	}

	return cli
}

type Payments interface {
	RefundTicket(ctx context.Context, request *RefundTicketRequest) error
}

type DeadNation interface {
	BookTickets(ctx context.Context, request *BookTicketsRequest) error
}

type Receipts interface {
	IssueReceipt(ctx context.Context, request *IssueReceiptRequest) (*IssueReceiptResponse, error)
	RefundReceipt(ctx context.Context, request *RefundReceiptRequest) error
}

type Files interface {
	SaveFile(ctx context.Context, request *SaveFileRequest) error
}

type Spreadsheet interface {
	AppendTicketToPrint(ctx context.Context, row []string) error
	AppendTicketToRefund(ctx context.Context, row []string) error
}

type Transport interface {
	BookFlight(ctx context.Context, request *BookFlightRequest) (*BookFlightResponse, error)
	BookTaxi(ctx context.Context, request *BookTaxiRequest) (*BookTaxiResponse, error)
	CancelFlight(ctx context.Context, request *CancelFlightRequest) error
}
