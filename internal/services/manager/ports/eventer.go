package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
)

type Eventer interface {
	VIPBundleFinalized(ctx context.Context, success bool, bundle *domain.VIPBundle) error
}
