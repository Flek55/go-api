package handler

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/http/mapper"
	"bookings-api/internal/http/response"
	"bookings-api/internal/pkg"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SlotService interface {
	ListAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error)
}

type SlotHandler struct {
	service SlotService
}

func NewSlotHandler(s SlotService) *SlotHandler {
	return &SlotHandler{
		service: s,
	}
}

// GetSlots godoc
// @Summary Получить доступные слоты
// @Tags slots
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "ID переговорки"
// @Param date query string true "Дата в формате YYYY-MM-DD"
// @Success 200 {object} response.SlotsListResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /rooms/{roomId}/slots/list [get]
func (h *SlotHandler) GetSlots(c *gin.Context) {
	dateParam := c.Query("date")
	if dateParam == "" {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, "missing date")
		return
	}

	date, err := time.Parse("2006-01-02", dateParam)
	if err != nil {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, "invalid date")
		return
	}

	roomIDParam := c.Param("roomId")
	roomId, err := uuid.Parse(roomIDParam)
	if err != nil {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, "invalid room id")
		return
	}

	slotsDomain, err := h.service.ListAvailableSlots(c.Request.Context(), roomId, date)
	if err != nil {
		switch {
		case errors.Is(err, pkg.ErrorRoomNotFound):
			response.WriteError(c, http.StatusNotFound, response.ErrorCodeRoomNotFound, err.Error())
			return
		default:
			response.WriteError(c, http.StatusInternalServerError, response.ErrorCodeInternalError, err.Error())
			return
		}
	}

	slotsResponse := make([]response.Slot, 0, len(slotsDomain))
	for _, slot := range slotsDomain {
		slotsResponse = append(slotsResponse, mapper.SlotToResponse(slot))
	}

	c.JSON(http.StatusOK, gin.H{
		"slots": slotsResponse,
	})
}
