package domain

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

type Show struct {
	StartTime     time.Time
	DeadNation    *DeadNation
	ID            uuid.UUID
	Title         string
	Venue         string
	TicketsAmount int
}

func NewShowByID(id string) *Show {
	return &Show{
		StartTime:     time.Time{},
		DeadNation:    nil,
		ID:            uuid.Conv(id),
		Title:         "",
		Venue:         "",
		TicketsAmount: 0,
	}
}
