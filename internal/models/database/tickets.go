package database

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/cash"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

type Ticket struct {
	DeletedAt     *time.Time `db:"deleted_at"`
	TicketID      string     `db:"ticket_id"`
	Status        string     `db:"status"`
	PriceAmount   string     `db:"price_amount"`
	PriceCurrency string     `db:"price_currency"`
	CustomerEmail string     `db:"customer_email"`
}

func (t *Ticket) ToDomain() *domain.Ticket {
	return &domain.Ticket{
		ID:       uuid.Conv(t.TicketID),
		Status:   domain.TicketStatus(t.Status),
		Price:    cash.New(t.PriceAmount, t.PriceCurrency),
		Customer: email.Conv(t.CustomerEmail),
		Date:     time.Time{},
		Booking:  nil,
	}
}

func ToTicket(ticket *domain.Ticket) *Ticket {
	return &Ticket{
		TicketID:      ticket.ID.Value(),
		Status:        ticket.Status.String(),
		PriceAmount:   ticket.Price.Amount,
		PriceCurrency: ticket.Price.Currency.String(),
		CustomerEmail: ticket.Customer.Value(),
		DeletedAt:     nil,
	}
}
