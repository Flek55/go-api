package postgres

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/repository/postgres/mapper"
	"bookings-api/internal/repository/postgres/model"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SlotRepository struct {
	db *gorm.DB
}

func NewSlotRepository(db *gorm.DB) *SlotRepository {
	return &SlotRepository{
		db: db,
	}
}

func (r *SlotRepository) CreateSlots(ctx context.Context, slots []domain.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	slotModels := make([]model.Slot, 0, len(slots))
	for _, slot := range slots {
		slotModels = append(slotModels, mapper.SlotToModel(slot))
	}

	db := dbFromContext(ctx, r.db)
	return db.WithContext(ctx).Create(&slotModels).Error
}

func (r *SlotRepository) ListAvailableByRoomAndDate(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	var slotModels []model.Slot
	db := dbFromContext(ctx, r.db)
	err := db.WithContext(ctx).
		Model(&model.Slot{}).
		Where("room_id = ? AND start >= ? AND start < ?", roomID, dayStart, dayEnd).
		Where(`NOT EXISTS (
						SELECT 1
						FROM bookings
						WHERE bookings.slot_id = slots.id
						  AND bookings.status = ?
						)
		`, model.StatusActive).
		Order("start ASC").
		Find(&slotModels).Error
	if err != nil {
		return nil, err
	}

	slots := make([]domain.Slot, 0, len(slotModels))
	for _, slotModel := range slotModels {
		slots = append(slots, mapper.SlotToDomain(slotModel))
	}
	return slots, nil
}

func (r *SlotRepository) ListSlotsFromDateByRoomID(ctx context.Context, roomID uuid.UUID, fromDate time.Time, days int) ([]domain.Slot, error) {
	dayStart := time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.AddDate(0, 0, days)
	var slotModels []model.Slot
	db := dbFromContext(ctx, r.db)
	err := db.WithContext(ctx).
		Model(&model.Slot{}).
		Where("room_id = ? AND start >= ? AND start < ?", roomID, dayStart, dayEnd).
		Order("start ASC").
		Find(&slotModels).
		Error
	if err != nil {
		return []domain.Slot{}, err
	}
	slots := make([]domain.Slot, 0, len(slotModels))
	for _, slotModel := range slotModels {
		slots = append(slots, mapper.SlotToDomain(slotModel))
	}
	return slots, nil
}

func (r *SlotRepository) CreateSlotsIgnoreConflicts(ctx context.Context, missing []domain.Slot) error {
	if len(missing) == 0 {
		return nil
	}

	slotModels := make([]model.Slot, 0, len(missing))
	for _, slot := range missing {
		slotModels = append(slotModels, mapper.SlotToModel(slot))
	}

	db := dbFromContext(ctx, r.db)
	return db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "room_id"},
			{Name: "start"},
		},
		DoNothing: true,
	}).Create(&slotModels).Error
}
