package handler

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/http/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func checkRole(c *gin.Context, role domain.Role) bool {
	roleValue, exists := c.Get("role")
	if !exists {
		response.WriteError(c, http.StatusUnauthorized, response.ErrorCodeUnauthorized, "missing role")
		return false
	}

	roleDomain, ok := roleValue.(domain.Role)
	if !ok {
		response.WriteError(c, http.StatusUnauthorized, response.ErrorCodeUnauthorized, "invalid role")
		return false
	}

	if roleDomain != role {
		response.WriteError(c, http.StatusForbidden, response.ErrorCodeForbidden, "you are unable to do this operation")
		return false
	}
	return true
}

func getUserID(c *gin.Context) (uuid.UUID, bool) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.WriteError(c, http.StatusUnauthorized, response.ErrorCodeUnauthorized, "missing user id")
		return uuid.Nil, false
	}

	userIDString, ok := userIDValue.(string)
	if !ok {
		response.WriteError(c, http.StatusUnauthorized, response.ErrorCodeUnauthorized, "invalid user id")
		return uuid.Nil, false
	}

	userID, err := uuid.Parse(userIDString)
	if err != nil {
		response.WriteError(c, http.StatusUnauthorized, response.ErrorCodeUnauthorized, "invalid user id")
		return uuid.Nil, false
	}

	return userID, true
}
