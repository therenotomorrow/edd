package ticketrefundAPI

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/ex"
)

type Params struct {
	TicketID uuid.UUID `json:"ticket_id"`
}

func UnmarshalParams(etx echo.Context) (*Params, error) {
	var (
		err    error
		params = new(Params)
	)

	params.TicketID, err = uuid.Parse(etx.Param("ticket_id"))
	if err != nil {
		return nil, ex.Conv(err)
	}

	return params, nil
}

func Error(err error) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusInternalServerError, err)
}
