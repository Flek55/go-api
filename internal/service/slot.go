package service

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/pkg"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type SlotRepository interface {
	CreateSlots(ctx context.Context, slots []domain.Slot) error
	ListAvailableByRoomAndDate(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error)
	ListSlotsFromDateByRoomID(ctx context.Context, roomID uuid.UUID, fromDate time.Time, days int) ([]domain.Slot, error)
	CreateSlotsIgnoreConflicts(ctx context.Context, missing []domain.Slot) error
}

type SlotService struct {
	roomsRepo    RoomRepository
	slotsRepo    SlotRepository
	scheduleRepo ScheduleRepository
}

func NewSlotService(slR SlotRepository, rR RoomRepository, sR ScheduleRepository) *SlotService {
	return &SlotService{
		slotsRepo:    slR,
		roomsRepo:    rR,
		scheduleRepo: sR,
	}
}

func (s *SlotService) ListAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	if ok, err := s.roomsRepo.ExistsByID(ctx, roomID); err != nil {
		return []domain.Slot{}, err
	} else if !ok {
		return []domain.Slot{}, pkg.ErrorRoomNotFound
	}

	schedule, err := s.scheduleRepo.GetScheduleByRoomID(ctx, roomID)
	if err != nil {
		if errors.Is(err, pkg.ErrorScheduleNotFound) {
			return []domain.Slot{}, nil
		}
		return nil, err
	}

	todayUTC := time.Now().UTC().Truncate(24 * time.Hour)
	windowStart := todayUTC
	if date.After(todayUTC) {
		windowStart = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	}

	if err := s.ensureRollingWindow(ctx, schedule, windowStart, 7); err != nil {
		return nil, err
	}

	return s.slotsRepo.ListAvailableByRoomAndDate(ctx, roomID, date)
}

func (s *SlotService) ensureRollingWindow(ctx context.Context, schedule domain.Schedule, fromDate time.Time, days int) error {
	expected, err := generateSlotsForSchedule(schedule, fromDate, days)
	if err != nil {
		return err
	}
	existing, err := s.slotsRepo.ListSlotsFromDateByRoomID(ctx, schedule.RoomID, fromDate, days)
	if err != nil {
		return err
	}

	existingMap := map[string]struct{}{}
	for _, slot := range existing {
		key := slot.RoomID.String() + "|" + slot.Start.UTC().Format(time.RFC3339)
		existingMap[key] = struct{}{}
	}

	missing := make([]domain.Slot, 0)
	for _, slot := range expected {
		key := slot.RoomID.String() + "|" + slot.Start.UTC().Format(time.RFC3339)
		if _, ok := existingMap[key]; ok {
			continue
		}
		missing = append(missing, slot)
	}

	if len(missing) == 0 {
		return nil
	}

	return s.slotsRepo.CreateSlotsIgnoreConflicts(ctx, missing)
}
