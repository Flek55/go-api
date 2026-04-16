package model

import (
	"time"

	"github.com/google/uuid"
)

type Slot struct {
	ID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	RoomID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_room_start"`
	Room   *Room     `gorm:"foreignKey:RoomID"`
	Start  time.Time `gorm:"not null;uniqueIndex:idx_room_start"`
	End    time.Time `gorm:"not null;index"`
}
