package postgres

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/pkg"
	"bookings-api/internal/repository/postgres/mapper"
	"bookings-api/internal/repository/postgres/model"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type BookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) *BookingRepository {
	return &BookingRepository{
		db: db,
	}
}

func (r *BookingRepository) CreateBooking(ctx context.Context, booking domain.Booking) (domain.Booking, error) {
	bookingModel := mapper.BookingToModel(booking)
	if err := r.db.WithContext(ctx).Create(&bookingModel).Error; err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return domain.Booking{}, pkg.ErrorSlotAlreadyBooked
		}
		return domain.Booking{}, err
	}
	return mapper.BookingToDomain(bookingModel), nil
}

func (r *BookingRepository) GetSlotByID(ctx context.Context, slotID uuid.UUID) (domain.Slot, error) {
	var slotModel model.Slot
	if err := r.db.WithContext(ctx).First(&slotModel, "id = ?", slotID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Slot{}, pkg.ErrorSlotNotFound
		}
		return domain.Slot{}, err
	}
	return mapper.SlotToDomain(slotModel), nil
}

func (r *BookingRepository) HasActiveBookingBySlotID(ctx context.Context, slotID uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&model.Booking{}).
		Where("slot_id = ? AND status = ?", slotID, model.StatusActive).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *BookingRepository) GetUserBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	var userBookingsModel []model.Booking
	if err := r.db.WithContext(ctx).
		Joins("JOIN slots ON slots.id = bookings.slot_id").
		Where("bookings.user_id = ? AND slots.start >= ?", userID, time.Now().UTC()).
		Order("slots.start ASC").
		Find(&userBookingsModel).Error; err != nil {
		return []domain.Booking{}, err
	}
	userBookingsDomain := make([]domain.Booking, 0, len(userBookingsModel))
	for _, booking := range userBookingsModel {
		userBookingsDomain = append(userBookingsDomain, mapper.BookingToDomain(booking))
	}
	return userBookingsDomain, nil
}

func (r *BookingRepository) CancelBooking(ctx context.Context, bookingID uuid.UUID) (domain.Booking, error) {
	var bookingModel model.Booking
	if err := r.db.WithContext(ctx).First(&bookingModel, "id = ?", bookingID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Booking{}, pkg.ErrorBookingNotFound
		}
		return domain.Booking{}, err
	}

	bookingModel.Status = model.StatusCancelled
	if err := r.db.WithContext(ctx).Save(&bookingModel).Error; err != nil {
		return domain.Booking{}, err
	}
	return mapper.BookingToDomain(bookingModel), nil
}

func (r *BookingRepository) GetBookingByID(ctx context.Context, bookingID uuid.UUID) (domain.Booking, error) {
	var bookingModel model.Booking
	if err := r.db.WithContext(ctx).First(&bookingModel, "id = ?", bookingID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Booking{}, pkg.ErrorBookingNotFound
		}
		return domain.Booking{}, err
	}
	return mapper.BookingToDomain(bookingModel), nil
}

func (r *BookingRepository) ListBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	offset := (page - 1) * pageSize

	var total int64
	if err := r.db.WithContext(ctx).Model(&model.Booking{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var bookingModels []model.Booking
	if err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Order("id DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&bookingModels).Error; err != nil {
		return nil, 0, err
	}

	bookingDomains := make([]domain.Booking, 0, len(bookingModels))
	for _, booking := range bookingModels {
		bookingDomains = append(bookingDomains, mapper.BookingToDomain(booking))
	}
	return bookingDomains, int(total), nil
}
