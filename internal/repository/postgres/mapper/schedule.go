package mapper

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/repository/postgres/model"
)

func ScheduleToModel(schedule domain.Schedule) model.Schedule {
	return model.Schedule{
		ID:         schedule.ID,
		RoomID:     schedule.RoomID,
		DaysOfWeek: schedule.DaysOfWeek,
		StartTime:  schedule.StartTime,
		EndTime:    schedule.EndTime,
	}
}

func ScheduleToDomain(schedule model.Schedule) domain.Schedule {
	return domain.Schedule{
		ID:         schedule.ID,
		RoomID:     schedule.RoomID,
		DaysOfWeek: schedule.DaysOfWeek,
		StartTime:  schedule.StartTime,
		EndTime:    schedule.EndTime,
	}
}
