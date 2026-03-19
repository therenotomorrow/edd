package usecases

import (
	"context"

	"github.com/therenotomorrow/edd/internal/api/bookvipbundle/ports"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/ex"
)

const (
	ErrInvalidTicketsAmount ex.Error = "invalid tickets amount"
)

type UseCases struct {
	storage ports.Storage
	outbox  ports.Outbox
	uow     ports.UnitOfWork
}

func New(storage ports.Storage, outbox ports.Outbox, uow ports.UnitOfWork) *UseCases {
	return &UseCases{storage: storage, outbox: outbox, uow: uow}
}

func (use *UseCases) BookVIPBundle(ctx context.Context, bundle *domain.VIPBundle) (*domain.VIPBundle, error) {
	if bundle.Booking.TicketsAmount < 1 {
		return nil, ErrInvalidTicketsAmount
	}

	bundle.ID = uuid.New()
	bundle.Booking.ID = uuid.New()
	bundle.State = domain.VIPBundleStateInProgress

	err := use.uow.Do(ctx, func(ctx context.Context) error {
		err := use.storage.InsertVIPBundle(ctx, bundle)
		if err != nil {
			return ex.Conv(err)
		}

		err = use.outbox.VIPBundleInitialized(ctx, bundle)

		return ex.Conv(err)
	})
	if err != nil {
		bundle.State = domain.VIPBundleStateFailed
	}

	return bundle, ex.Conv(err)
}
