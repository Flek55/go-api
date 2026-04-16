package mapper

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/http/response"
)

func SlotToResponse(slot domain.Slot) response.Slot {
	return response.Slot{
		ID:     slot.ID,
		RoomID: slot.RoomID,
		Start:  slot.Start,
		End:    slot.End,
	}
}
