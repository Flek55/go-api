package middleware

import (
	"bookings-api/internal/auth"
	"bookings-api/internal/domain"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtManager := auth.NewJWTManager("secret")

	t.Run("rejects missing authorization header", func(t *testing.T) {
		router := gin.New()
		router.GET("/protected", AuthMiddleWare(jwtManager), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("injects claims for valid bearer token", func(t *testing.T) {
		token, err := jwtManager.GenerateToken(auth.DummyAdminID.String(), domain.RoleAdmin)
		if err != nil {
			t.Fatalf("GenerateToken returned error: %v", err)
		}

		router := gin.New()
		router.GET("/protected", AuthMiddleWare(jwtManager), func(c *gin.Context) {
			userID, _ := c.Get("user_id")
			role, _ := c.Get("role")
			if userID != auth.DummyAdminID.String() {
				t.Fatalf("unexpected user_id in context: %v", userID)
			}
			if role != domain.RoleAdmin {
				t.Fatalf("unexpected role in context: %v", role)
			}
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})
}
