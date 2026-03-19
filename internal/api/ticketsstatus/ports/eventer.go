package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
)

type Eventer interface {
	BookingConfirmed(ctx context.Context, ticket *domain.Ticket) error
	BookingCanceled(ctx context.Context, ticket *domain.Ticket) error
}
