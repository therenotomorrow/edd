package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

type Storage interface {
	UpdateVIPBundle(ctx context.Context, bundle *domain.VIPBundle) error
	SelectVIPBundleByBundleID(ctx context.Context, bid uuid.UUID) (*domain.VIPBundle, error)
	SelectVIPBundleByBookingID(ctx context.Context, bid uuid.UUID) (*domain.VIPBundle, error)
}
