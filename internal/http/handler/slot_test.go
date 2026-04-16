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
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type stubSlotService struct {
	listAvailableSlotsFn func(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error)
}

func (s stubSlotService) ListAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	if s.listAvailableSlotsFn != nil {
		return s.listAvailableSlotsFn(ctx, roomID, date)
	}
	return []domain.Slot{}, nil
}

func TestSlotHandlerGetSlots(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns bad request when date query is missing", func(t *testing.T) {
		handler := NewSlotHandler(stubSlotService{})

		router := gin.New()
		router.GET("/rooms/:roomId/slots/list", handler.GetSlots)

		req := httptest.NewRequest(http.MethodGet, "/rooms/"+uuid.New().String()+"/slots/list", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}

		var body response.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if body.Error.Code != response.ErrorCodeInvalidRequest {
			t.Fatalf("expected error code %s, got %s", response.ErrorCodeInvalidRequest, body.Error.Code)
		}
	})

	t.Run("returns bad request when date query is invalid", func(t *testing.T) {
		handler := NewSlotHandler(stubSlotService{})

		router := gin.New()
		router.GET("/rooms/:roomId/slots/list", handler.GetSlots)

		req := httptest.NewRequest(http.MethodGet, "/rooms/"+uuid.New().String()+"/slots/list?date=04-04-2026", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("returns bad request when room id is invalid", func(t *testing.T) {
		handler := NewSlotHandler(stubSlotService{})

		router := gin.New()
		router.GET("/rooms/:roomId/slots/list", handler.GetSlots)

		req := httptest.NewRequest(http.MethodGet, "/rooms/not-a-uuid/slots/list?date=2026-04-04", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("returns not found when room does not exist", func(t *testing.T) {
		handler := NewSlotHandler(stubSlotService{
			listAvailableSlotsFn: func(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
				return nil, pkg.ErrorRoomNotFound
			},
		})

		router := gin.New()
		router.GET("/rooms/:roomId/slots/list", handler.GetSlots)

		req := httptest.NewRequest(http.MethodGet, "/rooms/"+uuid.New().String()+"/slots/list?date=2026-04-04", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status 404, got %d", rec.Code)
		}

		var body response.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if body.Error.Code != response.ErrorCodeRoomNotFound {
			t.Fatalf("expected error code %s, got %s", response.ErrorCodeRoomNotFound, body.Error.Code)
		}
	})

	t.Run("returns internal error on unexpected service error", func(t *testing.T) {
		handler := NewSlotHandler(stubSlotService{
			listAvailableSlotsFn: func(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
				return nil, errors.New("db unavailable")
			},
		})

		router := gin.New()
		router.GET("/rooms/:roomId/slots/list", handler.GetSlots)

		req := httptest.NewRequest(http.MethodGet, "/rooms/"+uuid.New().String()+"/slots/list?date=2026-04-04", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", rec.Code)
		}
	})

	t.Run("returns slots on success", func(t *testing.T) {
		roomID := uuid.New()
		slotID := uuid.New()
		queryDate := time.Date(2026, 4, 4, 0, 0, 0, 0, time.UTC)
		start := time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC)
		end := start.Add(30 * time.Minute)

		handler := NewSlotHandler(stubSlotService{
			listAvailableSlotsFn: func(ctx context.Context, gotRoomID uuid.UUID, gotDate time.Time) ([]domain.Slot, error) {
				if gotRoomID != roomID {
					t.Fatalf("unexpected room id: got %s want %s", gotRoomID, roomID)
				}
				if !gotDate.Equal(queryDate) {
					t.Fatalf("unexpected date: got %s want %s", gotDate, queryDate)
				}
				return []domain.Slot{
					{
						ID:     slotID,
						RoomID: roomID,
						Start:  start,
						End:    end,
					},
				}, nil
			},
		})

		router := gin.New()
		router.GET("/rooms/:roomId/slots/list", handler.GetSlots)

		req := httptest.NewRequest(http.MethodGet, "/rooms/"+roomID.String()+"/slots/list?date=2026-04-04", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		var body struct {
			Slots []response.Slot `json:"slots"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if len(body.Slots) != 1 {
			t.Fatalf("expected 1 slot, got %d", len(body.Slots))
		}
		if body.Slots[0].ID != slotID {
			t.Fatalf("unexpected slot id: got %s want %s", body.Slots[0].ID, slotID)
		}
		if body.Slots[0].RoomID != roomID {
			t.Fatalf("unexpected room id: got %s want %s", body.Slots[0].RoomID, roomID)
		}
	})
}
