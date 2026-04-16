package handler

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/http/response"
	"bookings-api/internal/pkg"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type stubBookingService struct {
	createBookingFn              func(ctx context.Context, booking domain.Booking) (domain.Booking, error)
	getUserBookingsFn            func(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
	cancelBookingFn              func(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) (domain.Booking, error)
	listBookingsWithPaginationFn func(ctx context.Context, page, pageSise int) ([]domain.Booking, int, error)
}

func (s stubBookingService) CreateBooking(ctx context.Context, booking domain.Booking) (domain.Booking, error) {
	if s.createBookingFn != nil {
		return s.createBookingFn(ctx, booking)
	}
	return booking, nil
}

func (s stubBookingService) GetUserBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	if s.getUserBookingsFn != nil {
		return s.getUserBookingsFn(ctx, userID)
	}
	return nil, nil
}

func (s stubBookingService) CancelBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) (domain.Booking, error) {
	if s.cancelBookingFn != nil {
		return s.cancelBookingFn(ctx, bookingID, userID)
	}
	return domain.Booking{}, nil
}

func (s stubBookingService) ListBookingsWithPagination(ctx context.Context, page, pageSise int) ([]domain.Booking, int, error) {
	if s.listBookingsWithPaginationFn != nil {
		return s.listBookingsWithPaginationFn(ctx, page, pageSise)
	}
	return nil, 0, nil
}

func TestBookingHandlerListBookings(t *testing.T) {
	gin.SetMode(gin.TestMode)

	newRouter := func(handler *BookingHandler) *gin.Engine {
		router := gin.New()
		router.GET("/bookings/list", func(c *gin.Context) {
			c.Set("role", domain.RoleAdmin)
			handler.ListBookings(c)
		})
		return router
	}

	t.Run("returns bad request for invalid page", func(t *testing.T) {
		handler := NewBookingHandler(stubBookingService{})
		router := newRouter(handler)

		req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=abc", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("returns internal error when service fails", func(t *testing.T) {
		handler := NewBookingHandler(stubBookingService{
			listBookingsWithPaginationFn: func(ctx context.Context, page, pageSise int) ([]domain.Booking, int, error) {
				return nil, 0, errors.New("db failed")
			},
		})
		router := newRouter(handler)

		req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", rec.Code)
		}
	})

	t.Run("returns empty bookings page without panicking", func(t *testing.T) {
		handler := NewBookingHandler(stubBookingService{
			listBookingsWithPaginationFn: func(ctx context.Context, page, pageSise int) ([]domain.Booking, int, error) {
				return []domain.Booking{}, 1, nil
			},
		})
		router := newRouter(handler)

		req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=2&pageSize=20", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		var body struct {
			Bookings   []response.Booking  `json:"bookings"`
			Pagination response.Pagination `json:"pagination"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if len(body.Bookings) != 0 {
			t.Fatalf("expected empty bookings, got %d", len(body.Bookings))
		}
		if body.Pagination.Total != 1 {
			t.Fatalf("expected total 1, got %d", body.Pagination.Total)
		}
	})

	t.Run("maps invalid pagination error from service", func(t *testing.T) {
		handler := NewBookingHandler(stubBookingService{
			listBookingsWithPaginationFn: func(ctx context.Context, page, pageSise int) ([]domain.Booking, int, error) {
				return nil, 0, pkg.ErrorInvalidPagination
			},
		})
		router := newRouter(handler)

		req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=1&pageSize=20", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}
	})
}
