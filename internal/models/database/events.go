package database

import (
	"encoding/json"
	"time"

	"github.com/therenotomorrow/edd/internal/models/read"
)

type Event struct {
	EventID      string          `db:"event_id"`
	PublishedAt  time.Time       `db:"published_at"`
	EventName    string          `db:"event_name"`
	EventPayload json.RawMessage `db:"event_payload"`
}

func (e *Event) ToRead() *read.Event {
	return &read.Event{
		ID:          e.EventID,
		PublishedAt: e.PublishedAt,
		Name:        e.EventName,
		Payload:     e.EventPayload,
	}
}

func ToEvent(event *read.Event) *Event {
	return &Event{
		EventID:      event.ID,
		PublishedAt:  event.PublishedAt,
		EventName:    event.Name,
		EventPayload: event.Payload,
	}
}
