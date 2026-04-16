package mapper

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/http/request"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRoomMapper(t *testing.T) {
	desc := "desc"
	capacity := 8
	req := request.CreateRoomRequest{Name: "room", Description: &desc, Capacity: &capacity}
	room := CreateRoomRequestToDomain(req)
	if room.Name != "room" || room.Description != &desc || room.Capacity != &capacity {
		t.Fatal("unexpected room mapping from request")
	}

	now := time.Now().UTC()
	roomResp := RoomToResponse(domain.Room{
		ID:          uuid.New(),
		Name:        "room",
		Description: &desc,
		Capacity:    &capacity,
		CreatedAt:   now,
	})
	if roomResp.Name != "room" || roomResp.CreatedAt != now {
		t.Fatal("unexpected room response mapping")
	}
}

func TestScheduleSlotAndBookingMappers(t *testing.T) {
	roomID := uuid.New()
	slotID := uuid.New()
	userID := uuid.New()
	bookingID := uuid.New()
	now := time.Now().UTC()

	scheduleReq := request.CreateScheduleRequest{
		RoomID:     roomID.String(),
		DaysOfWeek: []int32{1, 2},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}
	schedule := CreateScheduleRequestToDomain(scheduleReq)
	if len(schedule.DaysOfWeek) != 2 || schedule.StartTime != "09:00" {
		t.Fatal("unexpected schedule request mapping")
	}

	scheduleResp := ScheduleToResponse(domain.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int32{1, 2},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if scheduleResp.RoomID != roomID {
		t.Fatal("unexpected schedule response mapping")
	}

	slotResp := SlotToResponse(domain.Slot{
		ID:     slotID,
		RoomID: roomID,
		Start:  now,
		End:    now.Add(30 * time.Minute),
	})
	if slotResp.ID != slotID || slotResp.RoomID != roomID {
		t.Fatal("unexpected slot response mapping")
	}

	booking := CreateBookingRequestToDomain(slotID)
	if booking.SlotID != slotID {
		t.Fatal("unexpected booking request mapping")
	}

	bookingResp := BookingToResponse(domain.Booking{
		ID:        bookingID,
		SlotID:    slotID,
		UserID:    userID,
		Status:    domain.StatusActive,
		CreatedAt: now,
	})
	if bookingResp.ID != bookingID || bookingResp.Status != "active" {
		t.Fatal("unexpected booking response mapping")
	}
}
