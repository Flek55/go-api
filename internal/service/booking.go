package service

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/pkg"
	"context"
	"time"

	"github.com/google/uuid"
)

type BookingRepository interface {
	CreateBooking(ctx context.Context, booking domain.Booking) (domain.Booking, error)
	GetSlotByID(ctx context.Context, slotID uuid.UUID) (domain.Slot, error)
	HasActiveBookingBySlotID(ctx context.Context, slotID uuid.UUID) (bool, error)
	GetUserBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
	CancelBooking(ctx context.Context, bookingID uuid.UUID) (domain.Booking, error)
	GetBookingByID(ctx context.Context, bookingID uuid.UUID) (domain.Booking, error)
	ListBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error)
}

type BookingService struct {
	bookingRepo BookingRepository
}

func NewBookingService(bR BookingRepository) *BookingService {
	return &BookingService{
		bookingRepo: bR,
	}
}

func (s *BookingService) CreateBooking(ctx context.Context, booking domain.Booking) (domain.Booking, error) {
	slot, err := s.bookingRepo.GetSlotByID(ctx, booking.SlotID)
	if err != nil {
		return domain.Booking{}, err
	}

	if slot.Start.Before(time.Now().UTC()) {
		return domain.Booking{}, pkg.ErrorInvalidStartTime
	}

	isBooked, err := s.bookingRepo.HasActiveBookingBySlotID(ctx, booking.SlotID)
	if err != nil {
		return domain.Booking{}, err
	}
	if isBooked {
		return domain.Booking{}, pkg.ErrorSlotAlreadyBooked
	}

	return s.bookingRepo.CreateBooking(ctx, booking)
}

func (s *BookingService) GetUserBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	return s.bookingRepo.GetUserBookings(ctx, userID)
}

func (s *BookingService) CancelBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) (domain.Booking, error) {
	booking, err := s.bookingRepo.GetBookingByID(ctx, bookingID)
	if err != nil {
		return domain.Booking{}, err
	}

	if booking.UserID != userID {
		return domain.Booking{}, pkg.ErrorBookingForbidden
	}

	if booking.Status == domain.StatusCancelled {
		return booking, nil
	}

	return s.bookingRepo.CancelBooking(ctx, bookingID)
}

func (s *BookingService) ListBookingsWithPagination(ctx context.Context, page, pageSise int) ([]domain.Booking, int, error) {
	if page < 1 || pageSise < 1 || pageSise > 100 {
		return nil, 0, pkg.ErrorInvalidPagination
	}

	return s.bookingRepo.ListBookings(ctx, page, pageSise)
}
