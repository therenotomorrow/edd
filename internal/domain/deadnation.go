package domain

import (
	"github.com/therenotomorrow/edd/internal/domain/uuid"
)

type DeadNation struct {
	ID uuid.UUID
}

func NewDeadNationByID(id string) *DeadNation {
	return &DeadNation{
		ID: uuid.Conv(id),
	}
}
