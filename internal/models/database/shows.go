package database

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

type Show struct {
	StartTime       time.Time `db:"start_time"`
	ShowID          string    `db:"show_id"`
	DeadNationID    string    `db:"dead_nation_id"`
	Title           string    `db:"title"`
	Venue           string    `db:"venue"`
	NumberOfTickets int       `db:"number_of_tickets"`
}

func (s *Show) ToDomain() *domain.Show {
	return &domain.Show{
		ID:            uuid.Conv(s.ShowID),
		TicketsAmount: s.NumberOfTickets,
		StartTime:     s.StartTime,
		Title:         s.Title,
		Venue:         s.Venue,
		DeadNation:    domain.NewDeadNationByID(s.DeadNationID),
	}
}

func ToShow(show *domain.Show) *Show {
	return &Show{
		ShowID:          show.ID.Value(),
		DeadNationID:    show.DeadNation.ID.Value(),
		NumberOfTickets: show.TicketsAmount,
		StartTime:       show.StartTime,
		Title:           show.Title,
		Venue:           show.Venue,
	}
}
