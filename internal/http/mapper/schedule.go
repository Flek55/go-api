package mapper

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/http/request"
	"bookings-api/internal/http/response"
)

func CreateScheduleRequestToDomain(schedule request.CreateScheduleRequest) domain.Schedule {
	return domain.Schedule{
		DaysOfWeek: schedule.DaysOfWeek,
		StartTime:  schedule.StartTime,
		EndTime:    schedule.EndTime,
	}
}

func ScheduleToResponse(schedule domain.Schedule) response.Schedule {
	return response.Schedule{
		ID:         schedule.ID,
		RoomID:     schedule.RoomID,
		DaysOfWeek: schedule.DaysOfWeek,
		StartTime:  schedule.StartTime,
		EndTime:    schedule.EndTime,
	}
}
