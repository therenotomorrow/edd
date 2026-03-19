package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/models/read"
)

type Storage interface {
	SelectEvents(ctx context.Context) ([]*read.Event, error)
}
