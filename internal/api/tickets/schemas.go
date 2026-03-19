package ticketsAPI

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/pkg/conv"
)

type Ticket struct {
	TicketID      string    `json:"ticket_id"`
	CustomerEmail string    `json:"customer_email"`
	Price         api.Money `json:"price"`
}

type Response []*Ticket

func MarshalResponse(tickets []*domain.Ticket) Response {
	return conv.Map(tickets, func(ticket *domain.Ticket) *Ticket {
		return &Ticket{
			TicketID:      ticket.ID.Value(),
			CustomerEmail: ticket.Customer.Value(),
			Price:         api.ToMoney(ticket.Price),
		}
	})
}

func Error(err error) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusInternalServerError, err)
}
