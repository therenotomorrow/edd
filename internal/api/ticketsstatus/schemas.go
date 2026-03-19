package ticketsstatusAPI

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api"
	"github.com/therenotomorrow/edd/internal/api/ticketsstatus/usecases"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/cash"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/pkg/conv"
	"github.com/therenotomorrow/edd/pkg/idempotent"
	"github.com/therenotomorrow/ex"
)

type Ticket struct {
	BookingID     string    `json:"booking_id"`
	TicketID      string    `json:"ticket_id"`
	Status        string    `json:"status"`
	Price         api.Money `json:"price"`
	CustomerEmail string    `json:"customer_email"`
}

type Payload struct {
	Tickets []Ticket `json:"tickets"`
}

func UnmarshalPayload(etx echo.Context) ([]*domain.Ticket, error) {
	var body Payload

	err := etx.Bind(&body)
	if err != nil {
		return nil, err
	}

	return conv.MapErr(body.Tickets, func(item Ticket) (*domain.Ticket, error) {
		return item.Unmarshal()
	})
}

func (t *Ticket) Unmarshal() (*domain.Ticket, error) {
	tid, err := uuid.Parse(t.TicketID)
	if err != nil {
		return nil, ex.Conv(err)
	}

	mail, err := email.Parse(t.CustomerEmail)
	if err != nil {
		return nil, ex.Conv(err)
	}

	bookingID, err := uuid.Parse(t.BookingID)
	if err != nil {
		return nil, ex.Conv(err)
	}

	booking := new(domain.Booking)
	booking.ID = bookingID

	return &domain.Ticket{
		ID:       tid,
		Status:   domain.NewTicketStatus(t.Status),
		Price:    cash.New(t.Price.Amount, t.Price.Currency),
		Customer: mail,
		Booking:  booking,
		Date:     time.Time{},
	}, nil
}

func Error(err error) *echo.HTTPError {
	switch {
	case errors.Is(err, idempotent.ErrMissingIdempotencyKey):
		return echo.NewHTTPError(http.StatusBadRequest, err)

	case errors.Is(err, usecases.ErrInvalidTicketStatus):
		return echo.NewHTTPError(http.StatusBadRequest, err)
	}

	return echo.NewHTTPError(http.StatusInternalServerError, err)
}
