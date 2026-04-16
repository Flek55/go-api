package service

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/pkg"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type stubScheduleRepository struct {
	existsByRoomIDFn    func(ctx context.Context, roomID uuid.UUID) (bool, error)
	createScheduleFn    func(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error)
	getScheduleByRoomID func(ctx context.Context, roomID uuid.UUID) (domain.Schedule, error)
}

type stubTransactor struct {
	withinTransactionFn func(ctx context.Context, fn func(ctx context.Context) error) error
}

func (s stubTransactor) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.withinTransactionFn != nil {
		return s.withinTransactionFn(ctx, fn)
	}
	return fn(ctx)
}

func (s stubScheduleRepository) ExistsByRoomID(ctx context.Context, roomID uuid.UUID) (bool, error) {
	if s.existsByRoomIDFn != nil {
		return s.existsByRoomIDFn(ctx, roomID)
	}
	return false, nil
}

func (s stubScheduleRepository) CreateSchedule(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
	if s.createScheduleFn != nil {
		return s.createScheduleFn(ctx, schedule)
	}
	return schedule, nil
}

func (s stubScheduleRepository) GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (domain.Schedule, error) {
	if s.getScheduleByRoomID != nil {
		return s.getScheduleByRoomID(ctx, roomID)
	}
	return domain.Schedule{}, nil
}

type stubRoomsRepository struct {
	existsByIDFn func(ctx context.Context, roomID uuid.UUID) (bool, error)
}

func (s stubRoomsRepository) GetAllRooms(ctx context.Context) ([]domain.Room, error) {
	return nil, nil
}

func (s stubRoomsRepository) CreateRoom(ctx context.Context, room domain.Room) (domain.Room, error) {
	return room, nil
}

func (s stubRoomsRepository) ExistsByID(ctx context.Context, roomID uuid.UUID) (bool, error) {
	if s.existsByIDFn != nil {
		return s.existsByIDFn(ctx, roomID)
	}
	return false, nil
}

type stubSlotRepository struct {
	createSlotsFn              func(ctx context.Context, slots []domain.Slot) error
	listAvailableByRoomAndDate func(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error)
	listSlotsFromDateByRoomID  func(ctx context.Context, roomID uuid.UUID, fromDate time.Time, days int) ([]domain.Slot, error)
	createSlotsIgnoreConflicts func(ctx context.Context, slots []domain.Slot) error
}

func (s stubSlotRepository) CreateSlots(ctx context.Context, slots []domain.Slot) error {
	if s.createSlotsFn != nil {
		return s.createSlotsFn(ctx, slots)
	}
	return nil
}

func (s stubSlotRepository) ListAvailableByRoomAndDate(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	if s.listAvailableByRoomAndDate != nil {
		return s.listAvailableByRoomAndDate(ctx, roomID, date)
	}
	return []domain.Slot{}, nil
}

func (s stubSlotRepository) ListSlotsFromDateByRoomID(ctx context.Context, roomID uuid.UUID, fromDate time.Time, days int) ([]domain.Slot, error) {
	if s.listSlotsFromDateByRoomID != nil {
		return s.listSlotsFromDateByRoomID(ctx, roomID, fromDate, days)
	}
	return []domain.Slot{}, nil
}

func (s stubSlotRepository) CreateSlotsIgnoreConflicts(ctx context.Context, slots []domain.Slot) error {
	if s.createSlotsIgnoreConflicts != nil {
		return s.createSlotsIgnoreConflicts(ctx, slots)
	}
	return nil
}

func TestScheduleServiceCreateSchedule(t *testing.T) {
	t.Run("creates schedule and slots for existing room without schedule", func(t *testing.T) {
		roomID := uuid.New()
		input := domain.Schedule{
			RoomID:     roomID,
			DaysOfWeek: []int32{1, 2, 3},
			StartTime:  "09:00",
			EndTime:    "10:30",
		}

		var createdSlots []domain.Slot

		service := NewScheduleService(
			stubScheduleRepository{
				existsByRoomIDFn: func(ctx context.Context, id uuid.UUID) (bool, error) {
					if id != roomID {
						t.Fatalf("unexpected room id: %s", id)
					}
					return false, nil
				},
				createScheduleFn: func(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
					if schedule.RoomID != roomID {
						t.Fatalf("unexpected room id passed to create: %s", schedule.RoomID)
					}
					if schedule.ID == uuid.Nil {
						t.Fatal("expected service to assign schedule id")
					}
					return schedule, nil
				},
			},
			stubRoomsRepository{
				existsByIDFn: func(ctx context.Context, id uuid.UUID) (bool, error) {
					if id != roomID {
						t.Fatalf("unexpected room id: %s", id)
					}
					return true, nil
				},
			},
			stubSlotRepository{
				createSlotsFn: func(ctx context.Context, slots []domain.Slot) error {
					createdSlots = slots
					return nil
				},
			},
			stubTransactor{},
		)

		got, err := service.CreateSchedule(context.Background(), input)
		if err != nil {
			t.Fatalf("CreateSchedule returned error: %v", err)
		}
		if got.ID == uuid.Nil {
			t.Fatal("expected created schedule to have id")
		}
		if len(createdSlots) == 0 {
			t.Fatal("expected slots to be generated")
		}
		for _, slot := range createdSlots {
			if slot.ID == uuid.Nil {
				t.Fatal("expected generated slot to have id")
			}
			if slot.RoomID != roomID {
				t.Fatalf("unexpected slot room id: %s", slot.RoomID)
			}
			if !slot.Start.Before(slot.End) {
				t.Fatal("expected slot start before slot end")
			}
			if slot.End.Sub(slot.Start) != 30*time.Minute {
				t.Fatalf("expected 30 minute slot, got %s", slot.End.Sub(slot.Start))
			}
		}
	})

	t.Run("returns room not found when room does not exist", func(t *testing.T) {
		service := NewScheduleService(
			stubScheduleRepository{},
			stubRoomsRepository{
				existsByIDFn: func(ctx context.Context, roomID uuid.UUID) (bool, error) {
					return false, nil
				},
			},
			stubSlotRepository{},
			stubTransactor{},
		)

		_, err := service.CreateSchedule(context.Background(), domain.Schedule{
			RoomID:     uuid.New(),
			DaysOfWeek: []int32{1},
			StartTime:  "09:00",
			EndTime:    "09:30",
		})

		if !errors.Is(err, pkg.ErrorRoomNotFound) {
			t.Fatalf("expected room not found error, got %v", err)
		}
	})

	t.Run("returns schedule exists when room already has schedule", func(t *testing.T) {
		service := NewScheduleService(
			stubScheduleRepository{
				existsByRoomIDFn: func(ctx context.Context, roomID uuid.UUID) (bool, error) {
					return true, nil
				},
			},
			stubRoomsRepository{
				existsByIDFn: func(ctx context.Context, roomID uuid.UUID) (bool, error) {
					return true, nil
				},
			},
			stubSlotRepository{},
			stubTransactor{},
		)

		_, err := service.CreateSchedule(context.Background(), domain.Schedule{
			RoomID:     uuid.New(),
			DaysOfWeek: []int32{1},
			StartTime:  "09:00",
			EndTime:    "09:30",
		})

		if !errors.Is(err, pkg.ErrorScheduleExists) {
			t.Fatalf("expected schedule exists error, got %v", err)
		}
	})

	t.Run("returns invalid days of week for duplicates", func(t *testing.T) {
		service := NewScheduleService(
			stubScheduleRepository{},
			stubRoomsRepository{},
			stubSlotRepository{},
			stubTransactor{},
		)

		_, err := service.CreateSchedule(context.Background(), domain.Schedule{
			RoomID:     uuid.New(),
			DaysOfWeek: []int32{1, 1},
			StartTime:  "09:00",
			EndTime:    "09:30",
		})

		if !errors.Is(err, pkg.ErrorInvalidDaysOfWeek) {
			t.Fatalf("expected invalid days of week error, got %v", err)
		}
	})

	t.Run("returns invalid end time for interval not divisible by 30 minutes", func(t *testing.T) {
		service := NewScheduleService(
			stubScheduleRepository{},
			stubRoomsRepository{},
			stubSlotRepository{},
			stubTransactor{},
		)

		_, err := service.CreateSchedule(context.Background(), domain.Schedule{
			RoomID:     uuid.New(),
			DaysOfWeek: []int32{1},
			StartTime:  "09:00",
			EndTime:    "10:10",
		})

		if !errors.Is(err, pkg.ErrorInvalidEndTime) {
			t.Fatalf("expected invalid end time error, got %v", err)
		}
	})

	t.Run("propagates room repository errors", func(t *testing.T) {
		expectedErr := errors.New("db unavailable")
		service := NewScheduleService(
			stubScheduleRepository{},
			stubRoomsRepository{
				existsByIDFn: func(ctx context.Context, roomID uuid.UUID) (bool, error) {
					return false, expectedErr
				},
			},
			stubSlotRepository{},
			stubTransactor{},
		)

		_, err := service.CreateSchedule(context.Background(), domain.Schedule{
			RoomID:     uuid.New(),
			DaysOfWeek: []int32{1},
			StartTime:  "09:00",
			EndTime:    "09:30",
		})

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected repository error, got %v", err)
		}
	})

	t.Run("propagates slot repository errors", func(t *testing.T) {
		expectedErr := errors.New("insert slots failed")
		service := NewScheduleService(
			stubScheduleRepository{
				existsByRoomIDFn: func(ctx context.Context, roomID uuid.UUID) (bool, error) {
					return false, nil
				},
				createScheduleFn: func(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
					return schedule, nil
				},
			},
			stubRoomsRepository{
				existsByIDFn: func(ctx context.Context, roomID uuid.UUID) (bool, error) {
					return true, nil
				},
			},
			stubSlotRepository{
				createSlotsFn: func(ctx context.Context, slots []domain.Slot) error {
					if len(slots) == 0 {
						t.Fatal("expected generated slots before repository error")
					}
					return expectedErr
				},
			},
			stubTransactor{},
		)

		_, err := service.CreateSchedule(context.Background(), domain.Schedule{
			RoomID:     uuid.New(),
			DaysOfWeek: []int32{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		})

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected slot repository error, got %v", err)
		}
	})
}

func TestGenerateSlotsForSchedule(t *testing.T) {
	roomID := uuid.New()
	schedule := domain.Schedule{
		RoomID:     roomID,
		DaysOfWeek: []int32{1},
		StartTime:  "09:00",
		EndTime:    "10:30",
	}

	todayUTC := time.Date(2026, 4, 6, 12, 0, 0, 0, time.UTC) // Monday

	slots, err := generateSlotsForSchedule(schedule, todayUTC, 1)
	if err != nil {
		t.Fatalf("generateSlotsForSchedule returned error: %v", err)
	}

	if len(slots) != 3 {
		t.Fatalf("expected 3 slots, got %d", len(slots))
	}

	expectedStarts := []time.Time{
		time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC),
		time.Date(2026, 4, 6, 9, 30, 0, 0, time.UTC),
		time.Date(2026, 4, 6, 10, 0, 0, 0, time.UTC),
	}

	for i, slot := range slots {
		if slot.ID == uuid.Nil {
			t.Fatalf("expected slot %d to have id", i)
		}
		if slot.RoomID != roomID {
			t.Fatalf("expected slot room id %s, got %s", roomID, slot.RoomID)
		}
		if !slot.Start.Equal(expectedStarts[i]) {
			t.Fatalf("unexpected slot start at index %d: got %s want %s", i, slot.Start, expectedStarts[i])
		}
		if slot.End.Sub(slot.Start) != 30*time.Minute {
			t.Fatalf("expected slot duration 30 minutes, got %s", slot.End.Sub(slot.Start))
		}
	}
}
