package usecases

import (
	"context"

	"github.com/therenotomorrow/edd/internal/api/shows/ports"
	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/ex"
)

type UseCases struct {
	storage ports.Storage
}

func New(storage ports.Storage) *UseCases {
	return &UseCases{storage: storage}
}

func (use *UseCases) CreateShow(ctx context.Context, show *domain.Show) (*domain.Show, error) {
	show.ID = uuid.New()

	err := use.storage.InsertShow(ctx, show)

	return show, ex.Conv(err)
}
