package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthCheckHandler struct{}

func NewHealthCheckHandler() *HealthCheckHandler {
	return &HealthCheckHandler{}
}

// Info godoc
// @Summary Healthcheck
// @Description Возвращает 200 OK на любой запрос.
// @Tags misc
// @Produce json
// @Success 200 {object} response.InfoResponse
// @Router /_info [get]
func (h *HealthCheckHandler) Info(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{})
}
