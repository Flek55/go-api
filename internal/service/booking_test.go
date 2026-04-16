package service

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/pkg"
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type stubBookingRepository struct {
	createBookingFn        func(ctx context.Context, booking domain.Booking) (domain.Booking, error)
	getSlotByIDFn          func(ctx context.Context, slotID uuid.UUID) (domain.Slot, error)
	hasActiveBookingBySlot func(ctx context.Context, slotID uuid.UUID) (bool, error)
	getUserBookingsFn      func(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
	cancelBookingFn        func(ctx context.Context, bookingID uuid.UUID) (domain.Booking, error)
	getBookingByIDFn       func(ctx context.Context, bookingID uuid.UUID) (domain.Booking, error)
	listBookingsFn         func(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error)
}

func (s stubBookingRepository) CreateBooking(ctx context.Context, booking domain.Booking) (domain.Booking, error) {
	if s.createBookingFn != nil {
		return s.createBookingFn(ctx, booking)
	}
	return booking, nil
}

func (s stubBookingRepository) GetSlotByID(ctx context.Context, slotID uuid.UUID) (domain.Slot, error) {
	if s.getSlotByIDFn != nil {
		return s.getSlotByIDFn(ctx, slotID)
	}
	return domain.Slot{}, nil
}

func (s stubBookingRepository) HasActiveBookingBySlotID(ctx context.Context, slotID uuid.UUID) (bool, error) {
	if s.hasActiveBookingBySlot != nil {
		return s.hasActiveBookingBySlot(ctx, slotID)
	}
	return false, nil
}

func (s stubBookingRepository) GetUserBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	if s.getUserBookingsFn != nil {
		return s.getUserBookingsFn(ctx, userID)
	}
	return nil, nil
}

func (s stubBookingRepository) CancelBooking(ctx context.Context, bookingID uuid.UUID) (domain.Booking, error) {
	if s.cancelBookingFn != nil {
		return s.cancelBookingFn(ctx, bookingID)
	}
	return domain.Booking{}, nil
}

func (s stubBookingRepository) GetBookingByID(ctx context.Context, bookingID uuid.UUID) (domain.Booking, error) {
	if s.getBookingByIDFn != nil {
		return s.getBookingByIDFn(ctx, bookingID)
	}
	return domain.Booking{}, nil
}

func (s stubBookingRepository) ListBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	if s.listBookingsFn != nil {
		return s.listBookingsFn(ctx, page, pageSize)
	}
	return nil, 0, nil
}

func TestBookingServiceListBookingsWithPagination(t *testing.T) {
	t.Run("returns invalid pagination error for bad params", func(t *testing.T) {
		service := NewBookingService(stubBookingRepository{})

		_, _, err := service.ListBookingsWithPagination(context.Background(), 0, 20)
		if !errors.Is(err, pkg.ErrorInvalidPagination) {
			t.Fatalf("expected invalid pagination error, got %v", err)
		}
	})

	t.Run("returns empty page when page is out of range", func(t *testing.T) {
		bookings := []domain.Booking{
			{ID: uuid.New()},
			{ID: uuid.New()},
		}
		service := NewBookingService(stubBookingRepository{
			listBookingsFn: func(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
				if page != 2 {
					t.Fatalf("unexpected page: %d", page)
				}
				if pageSize != 20 {
					t.Fatalf("unexpected page size: %d", pageSize)
				}
				return []domain.Booking{}, len(bookings), nil
			},
		})

		got, total, err := service.ListBookingsWithPagination(context.Background(), 2, 20)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if total != len(bookings) {
			t.Fatalf("expected total %d, got %d", len(bookings), total)
		}
		if len(got) != 0 {
			t.Fatalf("expected empty page, got %d bookings", len(got))
		}
	})
}
