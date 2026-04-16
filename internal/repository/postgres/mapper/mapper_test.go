package mapper

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/repository/postgres/model"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestUserAndRoomMappers(t *testing.T) {
	now := time.Now().UTC()
	desc := "desc"
	capacity := 10

	userID := uuid.New()
	userModel := UserToModel(domain.User{
		ID:        userID,
		Email:     "user@example.com",
		Role:      domain.RoleUser,
		CreatedAt: now,
	})
	if userModel.ID != userID || userModel.Role != model.RoleUser {
		t.Fatal("unexpected user to model mapping")
	}

	userDomain := UserToDomain(userModel)
	if userDomain.ID != userID || userDomain.Role != domain.RoleUser {
		t.Fatal("unexpected user to domain mapping")
	}

	roomID := uuid.New()
	roomModel := RoomToModel(domain.Room{
		ID:          roomID,
		Name:        "room",
		Description: &desc,
		Capacity:    &capacity,
		CreatedAt:   now,
	})
	if roomModel.ID != roomID || roomModel.Name != "room" {
		t.Fatal("unexpected room to model mapping")
	}

	roomDomain := RoomToDomain(roomModel)
	if roomDomain.ID != roomID || roomDomain.Name != "room" {
		t.Fatal("unexpected room to domain mapping")
	}
}

func TestScheduleSlotAndBookingMappers(t *testing.T) {
	now := time.Now().UTC()
	roomID := uuid.New()
	slotID := uuid.New()
	bookingID := uuid.New()
	userID := uuid.New()
	link := "https://meet.example.com/1"

	scheduleModel := ScheduleToModel(domain.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int32{1, 2},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if scheduleModel.RoomID != roomID || len(scheduleModel.DaysOfWeek) != 2 {
		t.Fatal("unexpected schedule to model mapping")
	}

	scheduleDomain := ScheduleToDomain(scheduleModel)
	if scheduleDomain.RoomID != roomID || len(scheduleDomain.DaysOfWeek) != 2 {
		t.Fatal("unexpected schedule to domain mapping")
	}

	slotModel := SlotToModel(domain.Slot{
		ID:     slotID,
		RoomID: roomID,
		Start:  now,
		End:    now.Add(30 * time.Minute),
	})
	if slotModel.ID != slotID || slotModel.RoomID != roomID {
		t.Fatal("unexpected slot to model mapping")
	}

	slotDomain := SlotToDomain(slotModel)
	if slotDomain.ID != slotID || slotDomain.RoomID != roomID {
		t.Fatal("unexpected slot to domain mapping")
	}

	bookingModel := BookingToModel(domain.Booking{
		ID:             bookingID,
		SlotID:         slotID,
		UserID:         userID,
		Status:         domain.StatusActive,
		ConferenceLink: &link,
		CreatedAt:      now,
	})
	if bookingModel.ID != bookingID || bookingModel.Status != model.StatusActive {
		t.Fatal("unexpected booking to model mapping")
	}

	bookingDomain := BookingToDomain(bookingModel)
	if bookingDomain.ID != bookingID || bookingDomain.Status != domain.StatusActive {
		t.Fatal("unexpected booking to domain mapping")
	}
}
