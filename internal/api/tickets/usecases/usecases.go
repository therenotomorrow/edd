package usecases

import (
	"context"

	"github.com/therenotomorrow/edd/internal/api/tickets/ports"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/ex"
)

type UseCases struct {
	storage ports.Storage
}

func New(storage ports.Storage) *UseCases {
	return &UseCases{storage: storage}
}

func (use *UseCases) ListTickets(ctx context.Context) ([]*domain.Ticket, error) {
	tickets, err := use.storage.SelectTickets(ctx)

	return tickets, ex.Conv(err)
}
