package mapper

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/repository/postgres/model"
)

func SlotToModel(slot domain.Slot) model.Slot {
	return model.Slot{
		ID:     slot.ID,
		RoomID: slot.RoomID,
		Start:  slot.Start,
		End:    slot.End,
	}
}

func SlotToDomain(slot model.Slot) domain.Slot {
	return domain.Slot{
		ID:     slot.ID,
		RoomID: slot.RoomID,
		Start:  slot.Start,
		End:    slot.End,
	}
}
