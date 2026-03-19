package domain

import (
	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

const (
	VIPBundleStateUnknown VIPBundleState = "unknown"

	VIPBundleStateDone       VIPBundleState = "done"
	VIPBundleStateInProgress VIPBundleState = "inProgress"
	VIPBundleStateFailed     VIPBundleState = "failed"
)

var bundleStates = map[string]VIPBundleState{
	"unknown":    VIPBundleStateUnknown,
	"done":       VIPBundleStateDone,
	"inProgress": VIPBundleStateInProgress,
	"failed":     VIPBundleStateFailed,
}

type VIPBundleState string

func NewVIPBundleState(raw string) VIPBundleState {
	state, ok := bundleStates[raw]
	if !ok {
		return VIPBundleStateUnknown
	}

	return state
}

func (s VIPBundleState) String() string {
	return string(s)
}

func (s VIPBundleState) IsUnknown() bool {
	return s == VIPBundleStateUnknown
}

type VIPBundle struct {
	Booking       *Booking
	InboundFlight *Flight
	ReturnFlight  *Flight
	Taxi          *Taxi
	ID            uuid.UUID
	State         VIPBundleState
	Tickets       []*Ticket
	Passengers    []*Passenger
}
