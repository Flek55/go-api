package response

import "github.com/google/uuid"

type Schedule struct {
	ID         uuid.UUID `json:"id"`
	RoomID     uuid.UUID `json:"roomId"`
	DaysOfWeek []int32   `json:"daysOfWeek"`
	StartTime  string    `json:"startTime"`
	EndTime    string    `json:"endTime"`
}

type ScheduleResponse struct {
	Schedule Schedule `json:"schedule"`
}
