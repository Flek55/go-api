package request

type CreateScheduleRequest struct {
	RoomID     string  `json:"roomId" binding:"required"`
	DaysOfWeek []int32 `json:"daysOfWeek" binding:"required"`
	StartTime  string  `json:"startTime" binding:"required"`
	EndTime    string  `json:"endTime" binding:"required"`
}
