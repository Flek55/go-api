package domain

import "github.com/google/uuid"

type Schedule struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	DaysOfWeek []int32
	StartTime  string
	EndTime    string
}
