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

func TestSlotServiceListAvailableSlots(t *testing.T) {
	t.Run("returns room not found when room does not exist", func(t *testing.T) {
		service := NewSlotService(
			stubSlotRepository{},
			stubRoomsRepository{
				existsByIDFn: func(ctx context.Context, roomID uuid.UUID) (bool, error) {
					return false, nil
				},
			},
			stubScheduleRepository{},
		)

		_, err := service.ListAvailableSlots(context.Background(), uuid.New(), time.Now().UTC())
		if !errors.Is(err, pkg.ErrorRoomNotFound) {
			t.Fatalf("expected room not found error, got %v", err)
		}
	})

	t.Run("returns empty list when room has no schedule", func(t *testing.T) {
		service := NewSlotService(
			stubSlotRepository{
				listAvailableByRoomAndDate: func(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
					t.Fatal("did not expect slot repository call when schedule does not exist")
					return nil, nil
				},
			},
			stubRoomsRepository{
				existsByIDFn: func(ctx context.Context, roomID uuid.UUID) (bool, error) {
					return true, nil
				},
			},
			stubScheduleRepository{
				getScheduleByRoomID: func(ctx context.Context, roomID uuid.UUID) (domain.Schedule, error) {
					return domain.Schedule{}, pkg.ErrorScheduleNotFound
				},
			},
		)

		slots, err := service.ListAvailableSlots(context.Background(), uuid.New(), time.Now().UTC())
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(slots) != 0 {
			t.Fatalf("expected empty slots list, got %d items", len(slots))
		}
	})

	t.Run("returns available slots when room and schedule exist", func(t *testing.T) {
		roomID := uuid.New()
		queryDate := time.Date(2026, 4, 4, 0, 0, 0, 0, time.UTC)
		expectedSlots := []domain.Slot{
			{
				ID:     uuid.New(),
				RoomID: roomID,
				Start:  time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
				End:    time.Date(2026, 4, 4, 9, 30, 0, 0, time.UTC),
			},
		}

		service := NewSlotService(
			stubSlotRepository{
				listSlotsFromDateByRoomID: func(ctx context.Context, gotRoomID uuid.UUID, fromDate time.Time, days int) ([]domain.Slot, error) {
					if gotRoomID != roomID {
						t.Fatalf("unexpected room id in rolling window: got %s want %s", gotRoomID, roomID)
					}
					return []domain.Slot{}, nil
				},
				listAvailableByRoomAndDate: func(ctx context.Context, gotRoomID uuid.UUID, gotDate time.Time) ([]domain.Slot, error) {
					if gotRoomID != roomID {
						t.Fatalf("unexpected room id: got %s want %s", gotRoomID, roomID)
					}
					if !gotDate.Equal(queryDate) {
						t.Fatalf("unexpected date: got %s want %s", gotDate, queryDate)
					}
					return expectedSlots, nil
				},
			},
			stubRoomsRepository{
				existsByIDFn: func(ctx context.Context, roomID uuid.UUID) (bool, error) {
					return true, nil
				},
			},
			stubScheduleRepository{
				getScheduleByRoomID: func(ctx context.Context, gotRoomID uuid.UUID) (domain.Schedule, error) {
					if gotRoomID != roomID {
						t.Fatalf("unexpected room id in schedule repo: got %s want %s", gotRoomID, roomID)
					}
					return domain.Schedule{
						RoomID:     roomID,
						DaysOfWeek: []int32{6},
						StartTime:  "09:00",
						EndTime:    "09:30",
					}, nil
				},
			},
		)

		slots, err := service.ListAvailableSlots(context.Background(), roomID, queryDate)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(slots) != len(expectedSlots) {
			t.Fatalf("expected %d slots, got %d", len(expectedSlots), len(slots))
		}
		if slots[0].ID != expectedSlots[0].ID {
			t.Fatalf("unexpected slot id: got %s want %s", slots[0].ID, expectedSlots[0].ID)
		}
	})

	t.Run("propagates slot repository errors", func(t *testing.T) {
		expectedErr := errors.New("db failed")
		service := NewSlotService(
			stubSlotRepository{
				listSlotsFromDateByRoomID: func(ctx context.Context, roomID uuid.UUID, fromDate time.Time, days int) ([]domain.Slot, error) {
					return []domain.Slot{}, nil
				},
				listAvailableByRoomAndDate: func(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
					return nil, expectedErr
				},
			},
			stubRoomsRepository{
				existsByIDFn: func(ctx context.Context, roomID uuid.UUID) (bool, error) {
					return true, nil
				},
			},
			stubScheduleRepository{
				getScheduleByRoomID: func(ctx context.Context, roomID uuid.UUID) (domain.Schedule, error) {
					apiDay := int32(time.Now().UTC().Weekday())
					if apiDay == 0 {
						apiDay = 7
					}
					return domain.Schedule{
						RoomID:     roomID,
						DaysOfWeek: []int32{apiDay},
						StartTime:  "09:00",
						EndTime:    "09:30",
					}, nil
				},
			},
		)

		_, err := service.ListAvailableSlots(context.Background(), uuid.New(), time.Now().UTC())
		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected repository error, got %v", err)
		}
	})
}
