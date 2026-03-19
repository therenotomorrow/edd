package adapters

import (
	"context"

	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/models/database"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/edd/pkg/conv"
	"github.com/therenotomorrow/ex"
)

type Storage struct {
	db sql.Database
}

func NewStorage(db sql.Database) *Storage {
	return &Storage{db: db}
}

func (s *Storage) SelectEvents(ctx context.Context) ([]*read.Event, error) {
	var models []database.Event

	conn := s.db.Conn(ctx)

	err := conn.SelectContext(ctx, &models, `
		SELECT event_id, published_at, event_name, event_payload FROM events ORDER BY published_at;`,
	)

	return conv.Map(models, func(item database.Event) *read.Event {
		return item.ToRead()
	}), ex.Unexpected(err)
}
