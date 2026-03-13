package handlers

import (
	"net/http"
	"strconv"

	"todo-server/models"
	"todo-server/services"

	"github.com/gin-gonic/gin"
)

type ReminderHandler struct {
	service *services.ReminderService
}

func NewReminderHandler(service *services.ReminderService) *ReminderHandler {
	return &ReminderHandler{service: service}
}

func (h *ReminderHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的任务ID"))
		return
	}

	var req models.CreateReminderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	reminder, err := h.service.Create(userID, uint(taskID), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(reminder))
}

func (h *ReminderHandler) ListByTask(c *gin.Context) {
	userID := c.GetUint("userID")
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的任务ID"))
		return
	}

	reminders, err := h.service.ListByTask(userID, uint(taskID))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(reminders))
}

func (h *ReminderHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	reminderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的提醒ID"))
		return
	}

	var req models.UpdateReminderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	reminder, err := h.service.Update(userID, uint(reminderID), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(reminder))
}

func (h *ReminderHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userID")
	reminderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的提醒ID"))
		return
	}

	if err := h.service.Delete(userID, uint(reminderID)); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(nil))
}

func (h *ReminderHandler) GetPending(c *gin.Context) {
	userID := c.GetUint("userID")

	reminders, err := h.service.GetPending(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(models.ErrCodeInternal, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(reminders))
}
