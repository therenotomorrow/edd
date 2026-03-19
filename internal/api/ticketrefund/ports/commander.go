package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
)

type Commander interface {
	RefundTicket(ctx context.Context, ticket *domain.Ticket) error
}
