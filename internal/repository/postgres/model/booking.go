package model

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
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	SlotID         uuid.UUID `gorm:"type:uuid;not null;"`
	Slot           *Slot     `gorm:"foreignKey:SlotID;not null"`
	UserID         uuid.UUID `gorm:"type:uuid;not null;index"`
	User           *User     `gorm:"foreignKey:UserID;not null"`
	Status         Status    `gorm:"type:varchar(9);not null"`
	ConferenceLink *string
	CreatedAt      time.Time `gorm:"default:now()"`
}
