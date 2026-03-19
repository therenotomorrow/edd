package adapters

import (
	"context"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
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

func (s *Storage) SelectVIPBundleByBundleID(ctx context.Context, bid uuid.UUID) (*domain.VIPBundle, error) {
	var model database.VIPBundle

	conn := s.db.Conn(ctx)

	err := conn.GetContext(ctx, &model, `
		SELECT payload, booking_id, vip_bundle_id FROM vip_bundles WHERE vip_bundle_id = $1;`,
		bid.Value(),
	)
	if err != nil {
		return nil, ex.Unexpected(err)
	}

	bundle, err := model.ToDomain()

	return bundle, ex.Conv(err)
}

func (s *Storage) SelectVIPBundleByBookingID(ctx context.Context, bid uuid.UUID) (*domain.VIPBundle, error) {
	var model database.VIPBundle

	conn := s.db.Conn(ctx)

	err := conn.GetContext(ctx, &model, `
		SELECT payload, booking_id, vip_bundle_id FROM vip_bundles WHERE booking_id = $1;`,
		bid.Value(),
	)
	if err != nil {
		return nil, ex.Unexpected(err)
	}

	bundle, err := model.ToDomain()

	return bundle, ex.Conv(err)
}

func (s *Storage) UpdateVIPBundle(ctx context.Context, bundle *domain.VIPBundle) error {
	model, err := database.ToVIPBundle(bundle)
	if err != nil {
		return ex.Conv(err)
	}

	conn := s.db.Conn(ctx)

	_, err = conn.ExecContext(ctx, `
		UPDATE vip_bundles SET payload = $1 WHERE vip_bundle_id = $2;`,
		model.Payload, model.VipBundleID,
	)

	return ex.Unexpected(err)
}
