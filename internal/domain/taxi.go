package domain

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

type Taxi struct {
	BookedAt time.Time
	ID       uuid.UUID
}

func NewTaxiByID(id string) *Taxi {
	taxiID := uuid.Zero
	if id != "" {
		taxiID = uuid.Conv(id)
	}

	return &Taxi{
		BookedAt: time.Time{},
		ID:       taxiID,
	}
}

func (t *Taxi) IsBooked() bool {
	return !t.BookedAt.IsZero()
}
