package handlers

import (
	"net/http"
	"strconv"

	"todo-server/models"
	"todo-server/services"

	"github.com/gin-gonic/gin"
)

type StatsHandler struct {
	service *services.StatsService
}

func NewStatsHandler(service *services.StatsService) *StatsHandler {
	return &StatsHandler{service: service}
}

func (h *StatsHandler) GetOverview(c *gin.Context) {
	userID := c.GetUint("userID")

	stats, err := h.service.GetOverview(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(models.ErrCodeInternal, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(stats))
}

func (h *StatsHandler) GetCategoryStats(c *gin.Context) {
	userID := c.GetUint("userID")

	stats, err := h.service.GetCategoryStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(models.ErrCodeInternal, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(stats))
}

func (h *StatsHandler) GetTrend(c *gin.Context) {
	userID := c.GetUint("userID")

	days := 7
	if d := c.Query("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil && parsed > 0 && parsed <= 90 {
			days = parsed
		}
	}

	stats, err := h.service.GetTrend(userID, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(models.ErrCodeInternal, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(stats))
}

func (h *StatsHandler) GetPriorityStats(c *gin.Context) {
	userID := c.GetUint("userID")

	stats, err := h.service.GetPriorityStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(models.ErrCodeInternal, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(stats))
}
