package service

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/pkg"
	"context"
	"time"

	"github.com/google/uuid"
)

type ScheduleRepository interface {
	CreateSchedule(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error)
	ExistsByRoomID(ctx context.Context, roomID uuid.UUID) (bool, error)
	GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (domain.Schedule, error)
}

type ScheduleService struct {
	scheduleRepo ScheduleRepository
	roomsRepo    RoomRepository
	slotRepo     SlotRepository
	transactor   Transactor
}

type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

const (
	slotDuration        = 30 * time.Minute
	slotsGenerationDays = 7
)

func NewScheduleService(sR ScheduleRepository, rR RoomRepository, slR SlotRepository, tx Transactor) *ScheduleService {
	return &ScheduleService{
		scheduleRepo: sR,
		roomsRepo:    rR,
		slotRepo:     slR,
		transactor:   tx,
	}
}

func (s *ScheduleService) CreateSchedule(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
	if ok, err := validateSchedule(schedule); !ok {
		return domain.Schedule{}, err
	}

	if ok, err := s.roomsRepo.ExistsByID(ctx, schedule.RoomID); err != nil {
		return domain.Schedule{}, err
	} else if !ok {
		return domain.Schedule{}, pkg.ErrorRoomNotFound
	}

	if ok, err := s.scheduleRepo.ExistsByRoomID(ctx, schedule.RoomID); err != nil {
		return domain.Schedule{}, err
	} else if ok {
		return domain.Schedule{}, pkg.ErrorScheduleExists
	}

	schedule.ID = uuid.New()
	var createdSchedule domain.Schedule
	err := s.transactor.WithinTransaction(ctx, func(txCtx context.Context) error {
		var err error
		createdSchedule, err = s.scheduleRepo.CreateSchedule(txCtx, schedule)
		if err != nil {
			return err
		}

		slots, err := generateSlotsForSchedule(createdSchedule, time.Now().UTC(), slotsGenerationDays)
		if err != nil {
			return err
		}

		if len(slots) > 0 {
			if err := s.slotRepo.CreateSlots(txCtx, slots); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.Schedule{}, err
	}
	return createdSchedule, nil
}

func generateSlotsForSchedule(schedule domain.Schedule, todayUTC time.Time, days int) ([]domain.Slot, error) {
	startHour, startMinute, err := parseClock(schedule.StartTime)
	if err != nil {
		return nil, pkg.ErrorInvalidStartTime
	}

	endHour, endMinute, err := parseClock(schedule.EndTime)
	if err != nil {
		return nil, pkg.ErrorInvalidEndTime
	}

	allowedDays := make(map[int32]struct{}, len(schedule.DaysOfWeek))
	for _, day := range schedule.DaysOfWeek {
		allowedDays[day] = struct{}{}
	}

	baseDate := time.Date(todayUTC.Year(), todayUTC.Month(), todayUTC.Day(), 0, 0, 0, 0, time.UTC)
	slots := make([]domain.Slot, 0)

	for offset := 0; offset < days; offset++ {
		currentDate := baseDate.AddDate(0, 0, offset)
		if _, ok := allowedDays[toAPIDayOfWeek(currentDate.Weekday())]; !ok {
			continue
		}

		windowStart := time.Date(
			currentDate.Year(),
			currentDate.Month(),
			currentDate.Day(),
			startHour,
			startMinute,
			0,
			0,
			time.UTC,
		)
		windowEnd := time.Date(
			currentDate.Year(),
			currentDate.Month(),
			currentDate.Day(),
			endHour,
			endMinute,
			0,
			0,
			time.UTC,
		)
		for current := windowStart; current.Before(windowEnd); current = current.Add(slotDuration) {
			next := current.Add(slotDuration)
			slots = append(slots, domain.Slot{
				ID:     uuid.New(),
				RoomID: schedule.RoomID,
				Start:  current,
				End:    next,
			})
		}
	}
	return slots, nil
}

func parseClock(value string) (hour, minute int, err error) {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		return 0, 0, err
	}
	return parsed.Hour(), parsed.Minute(), nil
}

func toAPIDayOfWeek(weekday time.Weekday) int32 {
	if weekday == time.Sunday {
		return 7
	}
	return int32(weekday)
}

func validateSchedule(schedule domain.Schedule) (bool, error) {
	seen := make(map[int32]int)
	if len(schedule.DaysOfWeek) == 0 || len(schedule.DaysOfWeek) > 7 {
		return false, pkg.ErrorInvalidDaysOfWeek
	}
	for _, day := range schedule.DaysOfWeek {
		if day < 1 || day > 7 {
			return false, pkg.ErrorInvalidDaysOfWeek
		}
		seen[day]++
		if seen[day] == 2 {
			return false, pkg.ErrorInvalidDaysOfWeek
		}
	}

	start, err := time.Parse("15:04", schedule.StartTime)
	if err != nil {
		return false, pkg.ErrorInvalidStartTime
	}

	end, err := time.Parse("15:04", schedule.EndTime)
	if err != nil {
		return false, pkg.ErrorInvalidEndTime
	}

	if !start.Before(end) {
		return false, pkg.ErrorInvalidEndTime
	}
	if end.Sub(start)%(slotDuration) != 0 {
		return false, pkg.ErrorInvalidEndTime
	}
	return true, nil
}
