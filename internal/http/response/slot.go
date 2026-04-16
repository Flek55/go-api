package response

import (
	"time"

	"github.com/google/uuid"
)

type Slot struct {
	ID     uuid.UUID `json:"id"`
	RoomID uuid.UUID `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type SlotsListResponse struct {
	Slots []Slot `json:"slots"`
}
