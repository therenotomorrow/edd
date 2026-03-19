package bookticketsAPI

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api/booktickets/usecases"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/ex"
)

type Payload struct {
	ShowID          string `json:"show_id"`
	CustomerEmail   string `json:"customer_email"`
	NumberOfTickets int    `json:"number_of_tickets"`
}

func UnmarshalPayload(etx echo.Context) (*domain.Booking, error) {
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

	show := new(domain.Show)
	show.ID = showID

	return &domain.Booking{
		BookedAt:      time.Time{},
		Show:          show,
		ID:            uuid.Zero,
		Customer:      mail,
		TicketsAmount: body.NumberOfTickets,
	}, nil
}

type Response struct {
	BookingID string `json:"booking_id"`
}

func MarshalResponse(booking *domain.Booking) *Response {
	return &Response{
		BookingID: booking.ID.Value(),
	}
}

func Error(err error) *echo.HTTPError {
	switch {
	case errors.Is(err, usecases.ErrInvalidTicketsAmount):
		return echo.NewHTTPError(http.StatusBadRequest, err)

	case errors.Is(err, usecases.ErrNotEnoughSeatsAvailable):
		return echo.NewHTTPError(http.StatusBadRequest, err)
	}

	return echo.NewHTTPError(http.StatusInternalServerError, err)
}
