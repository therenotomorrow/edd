package adapters

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/models/database"
	"github.com/therenotomorrow/ex"
)

type Storage struct {
	db sql.Database
}

func NewStorage(db sql.Database) *Storage {
	return &Storage{db: db}
}

func (s *Storage) InsertVIPBundle(ctx context.Context, bundle *domain.VIPBundle) error {
	model, err := database.ToVIPBundle(bundle)
	if err != nil {
		return ex.Conv(err)
	}

	conn := s.db.Conn(ctx)

	_, err = conn.NamedExecContext(ctx, `
		INSERT INTO vip_bundles (vip_bundle_id, booking_id, payload)
		VALUES (:vip_bundle_id, :booking_id, :payload);`,
		model,
	)

	return ex.Unexpected(err)
}
