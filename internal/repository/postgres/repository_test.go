package postgres

import (
	"bookings-api/internal/app"
	"bookings-api/internal/config"
	"bookings-api/internal/domain"
	"bookings-api/internal/migrations"
	"bookings-api/internal/pkg"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestRepositoriesCRUD(t *testing.T) {
	db := openRepositoryTestDB(t)
	ctx := context.Background()

	authRepo := NewAuthRepository(db)
	roomRepo := NewRoomRepository(db)
	scheduleRepo := NewScheduleRepository(db)
	slotRepo := NewSlotRepository(db)
	bookingRepo := NewBookingRepository(db)

	user := domain.User{
		ID:    uuid.New(),
		Email: "repo-user@example.com",
		Role:  domain.RoleUser,
	}
	if err := authRepo.EnsureUser(ctx, user); err != nil {
		t.Fatalf("EnsureUser returned error: %v", err)
	}

	room, err := roomRepo.CreateRoom(ctx, domain.Room{
		ID:   uuid.New(),
		Name: "Repo Room",
	})
	if err != nil {
		t.Fatalf("CreateRoom returned error: %v", err)
	}

	exists, err := roomRepo.ExistsByID(ctx, room.ID)
	if err != nil || !exists {
		t.Fatalf("ExistsByID returned (%v, %v)", exists, err)
	}

	rooms, err := roomRepo.GetAllRooms(ctx)
	if err != nil || len(rooms) == 0 {
		t.Fatalf("GetAllRooms returned (%d, %v)", len(rooms), err)
	}

	schedule, err := scheduleRepo.CreateSchedule(ctx, domain.Schedule{
		ID:         uuid.New(),
		RoomID:     room.ID,
		DaysOfWeek: []int32{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if err != nil {
		t.Fatalf("CreateSchedule returned error: %v", err)
	}

	scheduleExists, err := scheduleRepo.ExistsByRoomID(ctx, room.ID)
	if err != nil || !scheduleExists {
		t.Fatalf("ExistsByRoomID returned (%v, %v)", scheduleExists, err)
	}

	gotSchedule, err := scheduleRepo.GetScheduleByRoomID(ctx, room.ID)
	if err != nil || gotSchedule.ID != schedule.ID {
		t.Fatalf("GetScheduleByRoomID returned (%v, %v)", gotSchedule.ID, err)
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	slot1 := domain.Slot{ID: uuid.New(), RoomID: room.ID, Start: today.Add(9 * time.Hour), End: today.Add(9*time.Hour + 30*time.Minute)}
	slot2 := domain.Slot{ID: uuid.New(), RoomID: room.ID, Start: today.Add(9*time.Hour + 30*time.Minute), End: today.Add(10 * time.Hour)}

	if err := slotRepo.CreateSlots(ctx, []domain.Slot{slot1, slot2}); err != nil {
		t.Fatalf("CreateSlots returned error: %v", err)
	}

	rangeSlots, err := slotRepo.ListSlotsFromDateByRoomID(ctx, room.ID, today, 1)
	if err != nil || len(rangeSlots) < 2 {
		t.Fatalf("ListSlotsFromDateByRoomID returned (%d, %v)", len(rangeSlots), err)
	}

	available, err := slotRepo.ListAvailableByRoomAndDate(ctx, room.ID, today)
	if err != nil || len(available) < 2 {
		t.Fatalf("ListAvailableByRoomAndDate returned (%d, %v)", len(available), err)
	}

	if err := slotRepo.CreateSlotsIgnoreConflicts(ctx, []domain.Slot{slot1}); err != nil {
		t.Fatalf("CreateSlotsIgnoreConflicts returned error: %v", err)
	}

	_, err = bookingRepo.GetSlotByID(ctx, slot1.ID)
	if err != nil {
		t.Fatalf("GetSlotByID returned error: %v", err)
	}

	booked, err := bookingRepo.HasActiveBookingBySlotID(ctx, slot1.ID)
	if err != nil || booked {
		t.Fatalf("HasActiveBookingBySlotID before create returned (%v, %v)", booked, err)
	}

	booking, err := bookingRepo.CreateBooking(ctx, domain.Booking{
		ID:     uuid.New(),
		SlotID: slot1.ID,
		UserID: user.ID,
		Status: domain.StatusActive,
	})
	if err != nil {
		t.Fatalf("CreateBooking returned error: %v", err)
	}

	booked, err = bookingRepo.HasActiveBookingBySlotID(ctx, slot1.ID)
	if err != nil || !booked {
		t.Fatalf("HasActiveBookingBySlotID after create returned (%v, %v)", booked, err)
	}

	gotBooking, err := bookingRepo.GetBookingByID(ctx, booking.ID)
	if err != nil || gotBooking.ID != booking.ID {
		t.Fatalf("GetBookingByID returned (%v, %v)", gotBooking.ID, err)
	}

	userBookings, err := bookingRepo.GetUserBookings(ctx, user.ID)
	if err != nil || len(userBookings) == 0 {
		t.Fatalf("GetUserBookings returned (%d, %v)", len(userBookings), err)
	}

	bookings, total, err := bookingRepo.ListBookings(ctx, 1, 20)
	if err != nil || total == 0 || len(bookings) == 0 {
		t.Fatalf("ListBookings returned (%d, %d, %v)", len(bookings), total, err)
	}

	cancelled, err := bookingRepo.CancelBooking(ctx, booking.ID)
	if err != nil {
		t.Fatalf("CancelBooking returned error: %v", err)
	}
	if cancelled.Status != domain.StatusCancelled {
		t.Fatalf("expected cancelled status, got %s", cancelled.Status)
	}
}

func TestScheduleRepositoryReturnsNotFound(t *testing.T) {
	db := openRepositoryTestDB(t)
	repo := NewScheduleRepository(db)

	_, err := repo.GetScheduleByRoomID(context.Background(), uuid.New())
	if !errors.Is(err, pkg.ErrorScheduleNotFound) {
		t.Fatalf("expected schedule not found error, got %v", err)
	}
}

func openRepositoryTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	cfg, err := config.InitConfig()
	if err != nil {
		t.Fatalf("InitConfig returned error: %v", err)
	}

	db, err := app.NewPostgresDatabase(cfg.Dsn)
	if err != nil {
		t.Skipf("repository integration db is unavailable: %v", err)
	}
	if err := migrations.Run(db); err != nil {
		t.Fatalf("migrations failed: %v", err)
	}
	if err := db.Exec("TRUNCATE TABLE bookings, slots, schedules, rooms, users CASCADE").Error; err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}
	return db
}
