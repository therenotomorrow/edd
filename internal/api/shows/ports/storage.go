package ports

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
)

type Storage interface {
	InsertShow(ctx context.Context, show *domain.Show) error
}
