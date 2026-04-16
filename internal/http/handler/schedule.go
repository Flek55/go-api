package handler

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/http/mapper"
	"bookings-api/internal/http/request"
	"bookings-api/internal/http/response"
	"bookings-api/internal/pkg"
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ScheduleService interface {
	CreateSchedule(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error)
}

type ScheduleHandler struct {
	service ScheduleService
}

func NewScheduleHandler(s ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{
		service: s,
	}
}

// CreateSchedule godoc
// @Summary Создать расписание переговорки
// @Tags schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "ID переговорки"
// @Param request body request.CreateScheduleRequest true "Параметры расписания"
// @Success 201 {object} response.ScheduleResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) CreateSchedule(c *gin.Context) {
	if !checkRole(c, domain.RoleAdmin) {
		return
	}

	var req request.CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
		return
	}

	roomIDParam := c.Param("roomId")
	roomId, err := uuid.Parse(roomIDParam)
	if err != nil {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, "invalid room id")
		return
	}
	if req.RoomID != "" && req.RoomID != roomId.String() {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, "roomId in path and body must match")
		return
	}

	scheduleDomain := mapper.CreateScheduleRequestToDomain(req)
	scheduleDomain.RoomID = roomId
	scheduleDomain, err = h.service.CreateSchedule(c.Request.Context(), scheduleDomain)
	if err != nil {
		switch {
		case errors.Is(err, pkg.ErrorRoomNotFound):
			response.WriteError(c, http.StatusNotFound, response.ErrorCodeRoomNotFound, err.Error())
			return
		case errors.Is(err, pkg.ErrorScheduleExists):
			response.WriteError(c, http.StatusConflict, response.ErrorCodeScheduleExists, err.Error())
			return
		case errors.Is(err, pkg.ErrorInvalidDaysOfWeek):
			response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
			return
		case errors.Is(err, pkg.ErrorInvalidStartTime):
			response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
			return
		case errors.Is(err, pkg.ErrorInvalidEndTime):
			response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
			return
		default:
			response.WriteError(c, http.StatusInternalServerError, response.ErrorCodeInternalError, err.Error())
			return
		}
	}
	c.JSON(http.StatusCreated, gin.H{
		"schedule": mapper.ScheduleToResponse(scheduleDomain),
	})
}
