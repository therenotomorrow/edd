package showsAPI

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/ex"
)

type Payload struct {
	StartTime       time.Time `json:"start_time"`
	DeadNationID    string    `json:"dead_nation_id"`
	Title           string    `json:"title"`
	Venue           string    `json:"venue"`
	NumberOfTickets int       `json:"number_of_tickets"`
}

func UnmarshalPayload(etx echo.Context) (*domain.Show, error) {
	var body Payload

	err := etx.Bind(&body)
	if err != nil {
		return nil, err
	}

	deadID, err := uuid.Parse(body.DeadNationID)
	if err != nil {
		return nil, ex.Conv(err)
	}

	deadNation := new(domain.DeadNation)
	deadNation.ID = deadID

	return &domain.Show{
		ID:            uuid.Zero,
		TicketsAmount: body.NumberOfTickets,
		StartTime:     body.StartTime,
		Title:         body.Title,
		Venue:         body.Venue,
		DeadNation:    deadNation,
	}, nil
}

type Response struct {
	ShowID string `json:"show_id"`
}

func MarshalResponse(show *domain.Show) *Response {
	return &Response{
		ShowID: show.ID.Value(),
	}
}

func Error(err error) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusInternalServerError, err)
}
