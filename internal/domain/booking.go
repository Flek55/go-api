package domain

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
)

type Booking struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	SlotID         uuid.UUID
	Status         Status
	ConferenceLink *string
	CreatedAt      time.Time
}
