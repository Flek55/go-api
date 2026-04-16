package mapper

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/repository/postgres/model"
)

func RoomToModel(room domain.Room) model.Room {
	return model.Room{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   room.CreatedAt,
	}
}

func RoomToDomain(room model.Room) domain.Room {
	return domain.Room{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   room.CreatedAt,
	}
}
