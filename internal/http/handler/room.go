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
)

type RoomService interface {
	ListRooms(context.Context) ([]domain.Room, error)
	CreateRoom(context.Context, domain.Room) (domain.Room, error)
}

type RoomHandler struct {
	service RoomService
}

func NewRoomHandler(s RoomService) *RoomHandler {
	return &RoomHandler{service: s}
}

// ListRooms godoc
// @Summary Список переговорок
// @Tags rooms
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.RoomsListResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /rooms/list [get]
func (h *RoomHandler) ListRooms(c *gin.Context) {
	rooms, err := h.service.ListRooms(c.Request.Context())
	if err != nil {
		response.WriteError(c, http.StatusInternalServerError, response.ErrorCodeInternalError, err.Error())
		return
	}

	roomsResponse := make([]response.Room, 0, len(rooms))
	for _, room := range rooms {
		roomsResponse = append(roomsResponse, mapper.RoomToResponse(room))
	}
	c.JSON(http.StatusOK, gin.H{
		"rooms": roomsResponse,
	})
}

// CreateRoom godoc
// @Summary Создать переговорку
// @Tags rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.CreateRoomRequest true "Данные переговорки"
// @Success 201 {object} response.RoomResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /rooms/create [post]
func (h *RoomHandler) CreateRoom(c *gin.Context) {
	if !checkRole(c, domain.RoleAdmin) {
		return
	}

	var room request.CreateRoomRequest
	if err := c.ShouldBindJSON(&room); err != nil {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
		return
	}

	roomDomain, err := h.service.CreateRoom(c.Request.Context(), mapper.CreateRoomRequestToDomain(room))
	if err != nil {
		if errors.Is(err, pkg.ErrorInvalidRoomCapacity) {
			response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
			return
		}
		response.WriteError(c, http.StatusInternalServerError, response.ErrorCodeInternalError, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"room": mapper.RoomToResponse(roomDomain),
	})
}
