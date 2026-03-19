package database

import (
	"encoding/json"

	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/ex"
)

type ReadBooking struct {
	BookingID string          `db:"booking_id"`
	Payload   json.RawMessage `db:"payload"`
}

func (b *ReadBooking) ToRead() (*read.Booking, error) {
	var booking read.Booking

	err := json.Unmarshal(b.Payload, &booking)

	return &booking, ex.Unknown(err)
}

func ToReadBooking(booking *read.Booking) (*ReadBooking, error) {
	payload, err := json.Marshal(booking)

	return &ReadBooking{
		BookingID: booking.BookingID,
		Payload:   payload,
	}, ex.Unknown(err)
}
