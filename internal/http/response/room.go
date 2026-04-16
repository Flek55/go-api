package response

import (
	"time"

	"github.com/google/uuid"
)

type Room struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Capacity    *int      `json:"capacity"`
	CreatedAt   time.Time `json:"createdAt"`
}

type RoomResponse struct {
	Room Room `json:"room"`
}

type RoomsListResponse struct {
	Rooms []Room `json:"rooms"`
}
