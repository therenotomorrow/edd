package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
)

type Outbox interface {
	VIPBundleInitialized(ctx context.Context, bundle *domain.VIPBundle) error
}
