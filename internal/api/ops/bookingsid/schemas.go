package bookingsidAPI

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api/ops/bookingsid/usecases"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/ex"
)

type Params struct {
	BookingID uuid.UUID `json:"booking_id"`
}

func UnmarshalParams(etx echo.Context) (*Params, error) {
	var (
		err    error
		params = new(Params)
	)

	params.BookingID, err = uuid.Parse(etx.Param("booking_id"))
	if err != nil {
		return nil, ex.Conv(err)
	}

	return params, nil
}

type Response *read.Booking

func MarshalResponse(booking *read.Booking) Response {
	return booking
}

func Error(err error) *echo.HTTPError {
	if errors.Is(err, usecases.ErrReadBookingNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, err)
	}

	return echo.NewHTTPError(http.StatusInternalServerError, err)
}
