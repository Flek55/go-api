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
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BookingService interface {
	CreateBooking(ctx context.Context, booking domain.Booking) (domain.Booking, error)
	GetUserBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
	CancelBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) (domain.Booking, error)
	ListBookingsWithPagination(ctx context.Context, page, pageSise int) ([]domain.Booking, int, error)
}

type BookingHandler struct {
	service BookingService
}

func NewBookingHandler(s BookingService) *BookingHandler {
	return &BookingHandler{
		service: s,
	}
}

// CreateBooking godoc
// @Summary Создать бронь
// @Tags bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.CreateBookingRequest true "Данные брони"
// @Success 201 {object} response.BookingResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /bookings/create [post]
func (h *BookingHandler) CreateBooking(c *gin.Context) {
	if !checkRole(c, domain.RoleUser) {
		return
	}

	var req request.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
		return
	}

	userID, ok := getUserID(c)
	if !ok {
		return
	}

	slotId, err := uuid.Parse(req.SlotID)
	if err != nil {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
		return
	}
	bookingDomain := mapper.CreateBookingRequestToDomain(slotId)
	bookingDomain.ID = uuid.New()
	bookingDomain.UserID = userID
	bookingDomain.Status = domain.StatusActive

	bookingDomain, err = h.service.CreateBooking(c.Request.Context(), bookingDomain)
	if err != nil {
		switch {
		case errors.Is(err, pkg.ErrorSlotNotFound):
			response.WriteError(c, http.StatusNotFound, response.ErrorCodeSlotNotFound, err.Error())
			return
		case errors.Is(err, pkg.ErrorSlotAlreadyBooked):
			response.WriteError(c, http.StatusConflict, response.ErrorCodeSlotAlreadyBooked, err.Error())
			return
		case errors.Is(err, pkg.ErrorInvalidStartTime):
			response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, "slot is in the past")
			return
		default:
			response.WriteError(c, http.StatusInternalServerError, response.ErrorCodeInternalError, err.Error())
			return
		}
	}
	c.JSON(http.StatusCreated, gin.H{
		"booking": mapper.BookingToResponse(bookingDomain),
	})
}

// GetUserBookings godoc
// @Summary Получить свои будущие брони
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.UserBookingsResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /bookings/my [get]
func (h *BookingHandler) GetUserBookings(c *gin.Context) {
	if !checkRole(c, domain.RoleUser) {
		return
	}

	userID, ok := getUserID(c)
	if !ok {
		return
	}

	bookingsDomain, err := h.service.GetUserBookings(c.Request.Context(), userID)
	if err != nil {
		switch {
		default:
			response.WriteError(c, http.StatusInternalServerError, response.ErrorCodeInternalError, err.Error())
			return
		}
	}
	bookingsResponse := make([]response.Booking, 0, len(bookingsDomain))
	for _, booking := range bookingsDomain {
		bookingsResponse = append(bookingsResponse, mapper.BookingToResponse(booking))
	}
	c.JSON(http.StatusOK, gin.H{
		"bookings": bookingsResponse,
	})
}

// CancelBooking godoc
// @Summary Отменить бронь
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Param bookingId path string true "ID брони"
// @Success 200 {object} response.BookingResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /bookings/{bookingId}/cancel [post]
func (h *BookingHandler) CancelBooking(c *gin.Context) {
	if !checkRole(c, domain.RoleUser) {
		return
	}

	userID, ok := getUserID(c)
	if !ok {
		return
	}

	bookingIDParam := c.Param("bookingId")
	bookingId, err := uuid.Parse(bookingIDParam)
	if err != nil {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, "invalid booking id")
		return
	}

	bookingDomain, err := h.service.CancelBooking(c.Request.Context(), bookingId, userID)
	if err != nil {
		switch {
		case errors.Is(err, pkg.ErrorBookingNotFound):
			response.WriteError(c, http.StatusNotFound, response.ErrorCodeBookingNotFound, err.Error())
			return
		case errors.Is(err, pkg.ErrorBookingForbidden):
			response.WriteError(c, http.StatusForbidden, response.ErrorCodeForbidden, err.Error())
			return
		default:
			response.WriteError(c, http.StatusInternalServerError, response.ErrorCodeInternalError, err.Error())
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"booking": mapper.BookingToResponse(bookingDomain),
	})
}

// ListBookings godoc
// @Summary Список всех броней
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Param page query int false "Номер страницы" minimum(1)
// @Param pageSize query int false "Размер страницы" minimum(1) maximum(100)
// @Success 200 {object} response.BookingsListResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /bookings/list [get]
func (h *BookingHandler) ListBookings(c *gin.Context) {
	if !checkRole(c, domain.RoleAdmin) {
		return
	}

	pageParam := c.Query("page")
	page, err := strconv.Atoi(pageParam)
	if pageParam == "" {
		page = 1
	} else if err != nil || page < 1 {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, "invalid page")
		return
	}

	pageSizeParam := c.Query("pageSize")
	pageSize, err := strconv.Atoi(pageSizeParam)
	if pageSizeParam == "" {
		pageSize = 20
	} else if err != nil || pageSize > 100 || pageSize < 1 {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, "invalid pageSize")
		return
	}

	bookingsDomain, total, err := h.service.ListBookingsWithPagination(c.Request.Context(), page, pageSize)
	if err != nil {
		switch {
		case errors.Is(err, pkg.ErrorInvalidPagination):
			response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
			return
		default:
			response.WriteError(c, http.StatusInternalServerError, response.ErrorCodeInternalError, err.Error())
			return
		}
	}

	bookingsResponse := make([]response.Booking, 0, len(bookingsDomain))
	for _, booking := range bookingsDomain {
		bookingsResponse = append(bookingsResponse, mapper.BookingToResponse(booking))
	}
	c.JSON(http.StatusOK, gin.H{
		"bookings":   bookingsResponse,
		"pagination": response.Pagination{Page: page, PageSize: pageSize, Total: total},
	})
}
