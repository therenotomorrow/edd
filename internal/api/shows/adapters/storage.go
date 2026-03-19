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

func (s *Storage) InsertShow(ctx context.Context, show *domain.Show) error {
	model := database.ToShow(show)

	conn := s.db.Conn(ctx)

	_, err := conn.NamedExecContext(ctx, `
		INSERT INTO shows (show_id, dead_nation_id, number_of_tickets, start_time, title, venue)
		VALUES (:show_id, :dead_nation_id, :number_of_tickets, :start_time, :title, :venue)
		ON CONFLICT DO NOTHING;`,
		model,
	)

	return ex.Unexpected(err)
}
