package read

import "time"

type Event struct {
	PublishedAt time.Time `json:"published_at"`
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Payload     []byte    `json:"payload"`
}
