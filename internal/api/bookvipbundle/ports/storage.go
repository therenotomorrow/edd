package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
)

type Storage interface {
	InsertVIPBundle(ctx context.Context, bundle *domain.VIPBundle) error
}
