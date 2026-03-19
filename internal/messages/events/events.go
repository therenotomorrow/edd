package events

import "github.com/therenotomorrow/ex"

const (
	ErrPublishEvent     ex.Error = "cannot publish event"
	ErrHandleEvent      ex.Error = "cannot handle event"
	ErrUnknownEventType ex.Error = "unknown event type"
	ErrInvalidEventType ex.Error = "invalid event type"
)

type Event interface {
	IsInternal() bool
}

type PrivateEvent struct{}

func (PrivateEvent) IsInternal() bool {
	return true
}

type PublicEvent struct{}

func (PublicEvent) IsInternal() bool {
	return false
}
