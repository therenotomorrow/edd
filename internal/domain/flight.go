package domain

import (
	"time"

	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

const (
	FlightTypeUnknown FlightType = "unknown"

	FlightTypeReturn  FlightType = "return"
	FlightTypeInbound FlightType = "inbound"
)

type FlightType string

func (t FlightType) String() string {
	return string(t)
}

func (t FlightType) IsUnknown() bool {
	return t == FlightTypeUnknown
}

type Flight struct {
	ID       uuid.UUID
	Type     FlightType
	BookedAt time.Time
	Tickets  []uuid.UUID
}

func NewFlightByID(id string, fType FlightType) *Flight {
	return &Flight{
		ID:       uuid.Conv(id),
		Type:     fType,
		BookedAt: time.Time{},
		Tickets:  make([]uuid.UUID, 0),
	}
}

func (f *Flight) IsBooked() bool {
	return !f.BookedAt.IsZero()
}

func (f *Flight) NotBooked() bool {
	return !f.IsBooked()
}

func (f *Flight) Equal(o *Flight) bool {
	return f.ID.Equal(o.ID)
}
