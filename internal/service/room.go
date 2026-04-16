package service

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/pkg"
	"context"

	"github.com/google/uuid"
)

type RoomRepository interface {
	GetAllRooms(ctx context.Context) ([]domain.Room, error)
	CreateRoom(ctx context.Context, room domain.Room) (domain.Room, error)
	ExistsByID(ctx context.Context, roomID uuid.UUID) (bool, error)
}

type RoomService struct {
	repo RoomRepository
}

func NewRoomService(r RoomRepository) *RoomService {
	return &RoomService{repo: r}
}

func (s *RoomService) ListRooms(ctx context.Context) ([]domain.Room, error) {
	return s.repo.GetAllRooms(ctx)
}

func (s *RoomService) CreateRoom(ctx context.Context, room domain.Room) (domain.Room, error) {
	if room.Capacity != nil && *room.Capacity <= 0 {
		return domain.Room{}, pkg.ErrorInvalidRoomCapacity
	}
	room.ID = uuid.New()
	return s.repo.CreateRoom(ctx, room)
}
