package read

import "time"

type Booking struct {
	BookedAt   time.Time         `json:"booked_at"`
	LastUpdate time.Time         `json:"last_update"`
	Tickets    map[string]Ticket `json:"tickets"`
	BookingID  string            `json:"booking_id"`
}

func (b *Booking) Update() {
	b.LastUpdate = time.Now()
}
