package mapper

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/http/request"
	"bookings-api/internal/http/response"
)

func CreateRoomRequestToDomain(req request.CreateRoomRequest) domain.Room {
	return domain.Room{
		Name:        req.Name,
		Description: req.Description,
		Capacity:    req.Capacity,
	}
}

func RoomToResponse(room domain.Room) response.Room {
	return response.Room{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   room.CreatedAt,
	}
}
