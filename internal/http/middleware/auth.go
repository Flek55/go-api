package middleware

import (
	"bookings-api/internal/auth"
	"bookings-api/internal/http/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleWare(jwtManager *auth.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.WriteError(c, http.StatusUnauthorized, response.ErrorCodeUnauthorized, "missing jwt-token")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			response.WriteError(c, http.StatusUnauthorized, response.ErrorCodeUnauthorized, "incorrect authorization bearer")
			c.Abort()
			return
		}

		claims, err := jwtManager.ParseToken(parts[1])
		if err != nil {
			response.WriteError(c, http.StatusUnauthorized, response.ErrorCodeUnauthorized, "invalid token")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}
