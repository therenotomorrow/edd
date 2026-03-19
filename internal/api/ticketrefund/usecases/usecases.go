package usecases

import (
	"context"

	"github.com/therenotomorrow/edd/internal/api/ticketrefund/ports"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/ex"
)

type UseCases struct {
	commander ports.Commander
}

func New(commander ports.Commander) *UseCases {
	return &UseCases{commander: commander}
}

func (use *UseCases) RefundTicket(ctx context.Context, tid uuid.UUID) error {
	ticket := domain.NewTicketByID(tid.Value())

	err := use.commander.RefundTicket(ctx, ticket)

	return ex.Conv(err)
}
