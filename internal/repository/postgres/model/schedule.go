package model

import (
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type Schedule struct {
	ID         uuid.UUID     `gorm:"type:uuid;primaryKey"`
	Room       *Room         `gorm:"foreignKey:RoomID"`
	RoomID     uuid.UUID     `gorm:"type:uuid;not null;uniqueIndex"`
	DaysOfWeek pq.Int32Array `gorm:"type:int[];not null"`
	StartTime  string        `gorm:"type:varchar(5);not null"`
	EndTime    string        `gorm:"type:varchar(5);not null"`
}
