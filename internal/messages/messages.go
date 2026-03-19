package messages

import (
	"time"

	"github.com/google/uuid"
	"github.com/therenotomorrow/ex"
)

const (
	ErrHandleMessage      ex.Error = "cannot handle message"
	ErrMissingMessageName ex.Error = "missing message name"
)

type Header struct {
	PublishedAt    time.Time `json:"published_at"`
	IdempotencyKey string    `json:"idempotency_key"`
	ID             uuid.UUID `json:"id"`
}

func NewHeader() Header {
	return NewIdempotentHeader(uuid.NewString())
}

func NewIdempotentHeader(idk string) Header {
	return Header{
		ID:             uuid.New(),
		PublishedAt:    time.Now(),
		IdempotencyKey: idk,
	}
}

func NewIdempotentKey(prefix, idk string) string {
	return prefix + ":" + idk
}
