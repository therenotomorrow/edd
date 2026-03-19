package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/models/read"
)

type Eventer interface {
	UpdateMade(ctx context.Context, booking *read.Booking) error
}
