package postgres

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/repository/postgres/mapper"
	"bookings-api/internal/repository/postgres/model"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoomRepository struct {
	db *gorm.DB
}

func NewRoomRepository(db *gorm.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) GetAllRooms(ctx context.Context) ([]domain.Room, error) {
	var roomsModel []model.Room
	if err := r.db.WithContext(ctx).Find(&roomsModel).Error; err != nil {
		return nil, err
	}
	var domainRooms = make([]domain.Room, 0, len(roomsModel))
	for _, room := range roomsModel {
		domainRooms = append(domainRooms, mapper.RoomToDomain(room))
	}
	return domainRooms, nil
}

func (r *RoomRepository) CreateRoom(ctx context.Context, room domain.Room) (domain.Room, error) {
	roomModel := mapper.RoomToModel(room)
	if err := r.db.WithContext(ctx).Create(&roomModel).Error; err != nil {
		return domain.Room{}, err
	}
	return mapper.RoomToDomain(roomModel), nil
}

func (r *RoomRepository) ExistsByID(ctx context.Context, roomID uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&model.Room{}).
		Where("id = ?", roomID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
