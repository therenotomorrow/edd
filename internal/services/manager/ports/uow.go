package ports

import "context"

type UnitOfWork interface {
	Do(ctx context.Context, unit func(ctx context.Context) error) error
}
