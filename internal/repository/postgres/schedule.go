package postgres

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/pkg"
	"bookings-api/internal/repository/postgres/mapper"
	"bookings-api/internal/repository/postgres/model"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type ScheduleRepository struct {
	db *gorm.DB
}

func NewScheduleRepository(db *gorm.DB) *ScheduleRepository {
	return &ScheduleRepository{
		db: db,
	}
}

func (r *ScheduleRepository) CreateSchedule(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
	scheduleModel := mapper.ScheduleToModel(schedule)
	db := dbFromContext(ctx, r.db)
	if err := db.WithContext(ctx).Create(&scheduleModel).Error; err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return domain.Schedule{}, pkg.ErrorScheduleExists
		}
		return domain.Schedule{}, err
	}
	return mapper.ScheduleToDomain(scheduleModel), nil
}

func (r *ScheduleRepository) ExistsByRoomID(ctx context.Context, roomID uuid.UUID) (bool, error) {
	var count int64
	db := dbFromContext(ctx, r.db)
	if err := db.WithContext(ctx).
		Model(&model.Schedule{}).
		Where("room_id = ?", roomID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ScheduleRepository) GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (domain.Schedule, error) {
	var scheduleModel model.Schedule
	db := dbFromContext(ctx, r.db)
	if err := db.WithContext(ctx).Where("room_id = ?", roomID).First(&scheduleModel).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Schedule{}, pkg.ErrorScheduleNotFound
		}
		return domain.Schedule{}, err
	}
	return mapper.ScheduleToDomain(scheduleModel), nil
}
