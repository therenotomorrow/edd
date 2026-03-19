package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/models/read"
)

type Storage interface {
	InsertEvent(ctx context.Context, event *read.Event) error
}
