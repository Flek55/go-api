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

type AuthService interface {
	DummyLogin(context.Context, domain.Role) (string, error)
	Register(context.Context, string, string, domain.Role) (domain.User, error)
	Login(context.Context, string, string) (string, error)
}

type AuthHandler struct {
	service AuthService
}

func NewAuthHandler(s AuthService) *AuthHandler {
	return &AuthHandler{service: s}
}

// DummyLogin godoc
// @Summary Получить тестовый JWT
// @Description Возвращает JWT для фиксированного пользователя с ролью admin или user.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body request.DummyLogin true "Роль тестового пользователя"
// @Success 200 {object} response.DummyLoginResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /dummyLogin [post]
func (h *AuthHandler) DummyLogin(c *gin.Context) {
	var req request.DummyLogin

	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
		return
	}

	token, err := h.service.DummyLogin(c.Request.Context(), req.Role)
	if err != nil {
		response.WriteError(c, http.StatusInternalServerError, response.ErrorCodeInternalError, err.Error())
		return
	}
	c.JSON(http.StatusOK, response.DummyLoginResponse{
		Token: token,
	})
}

// Register godoc
// @Summary Регистрация пользователя
// @Description Создаёт нового пользователя и возвращает его данные.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body request.RegisterRequest true "Данные пользователя"
// @Success 201 {object} response.UserResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
		return
	}

	user, err := h.service.Register(c.Request.Context(), req.Email, req.Password, req.Role)
	if err != nil {
		if errors.Is(err, pkg.ErrorUserAlreadyExists) {
			response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
			return
		}
		response.WriteError(c, http.StatusInternalServerError, response.ErrorCodeInternalError, err.Error())
		return
	}

	c.JSON(http.StatusCreated, response.UserResponse{
		User: mapper.UserToResponse(user),
	})
}

// Login godoc
// @Summary Авторизация по email и паролю
// @Description Возвращает JWT для зарегистрированного пользователя.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body request.LoginRequest true "Учётные данные"
// @Success 200 {object} response.DummyLoginResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteError(c, http.StatusBadRequest, response.ErrorCodeInvalidRequest, err.Error())
		return
	}

	token, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, pkg.ErrorInvalidCredentials) {
			response.WriteError(c, http.StatusUnauthorized, response.ErrorCodeUnauthorized, err.Error())
			return
		}
		response.WriteError(c, http.StatusInternalServerError, response.ErrorCodeInternalError, err.Error())
		return
	}

	c.JSON(http.StatusOK, response.DummyLoginResponse{
		Token: token,
	})
}
