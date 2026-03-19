package bookingsAPI

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/ex"
)

type Params struct {
	ReceiptIssueDate *time.Time `json:"receipt_issue_date"`
}

func UnmarshalParams(etx echo.Context) (*Params, error) {
	params := new(Params)

	if date := etx.QueryParam("receipt_issue_date"); date != "" {
		parsed, err := time.Parse(time.DateOnly, date)
		if err != nil {
			return nil, ex.Conv(err)
		}

		params.ReceiptIssueDate = &parsed
	}

	return params, nil
}

type Response []*read.Booking

func MarshalResponse(bookings []*read.Booking) Response {
	return bookings
}

func Error(err error) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusInternalServerError, err)
}
