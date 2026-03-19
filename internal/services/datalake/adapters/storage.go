package adapters

import (
	"context"

	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/models/database"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/ex"
)

type Storage struct {
	db sql.Database
}

func NewStorage(db sql.Database) *Storage {
	return &Storage{db: db}
}

func (s *Storage) InsertEvent(ctx context.Context, event *read.Event) error {
	model := database.ToEvent(event)

	conn := s.db.Conn(ctx)

	_, err := conn.NamedExecContext(ctx, `
		INSERT INTO events (event_id, published_at, event_name, event_payload)
		VALUES (:event_id, :published_at, :event_name, :event_payload)
		ON CONFLICT DO NOTHING;`,
		model,
	)

	return ex.Unexpected(err)
}
