package handlers

import (
	"net/http"
	"strconv"

	"todo-server/models"
	"todo-server/services"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	service *services.TaskService
}

func NewTaskHandler(service *services.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

func (h *TaskHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")

	var req models.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	task, err := h.service.Create(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(models.ErrCodeInternal, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(task))
}

func (h *TaskHandler) GetByID(c *gin.Context) {
	userID := c.GetUint("userID")
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的任务ID"))
		return
	}

	task, err := h.service.GetByID(userID, uint(taskID))
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(models.ErrCodeNotFound, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(task))
}

func (h *TaskHandler) List(c *gin.Context) {
	userID := c.GetUint("userID")

	var req models.TaskListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := h.service.List(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(models.ErrCodeInternal, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(resp))
}

func (h *TaskHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的任务ID"))
		return
	}

	var req models.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	task, err := h.service.Update(userID, uint(taskID), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(task))
}

func (h *TaskHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userID")
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的任务ID"))
		return
	}

	if err := h.service.Delete(userID, uint(taskID)); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(nil))
}

func (h *TaskHandler) Complete(c *gin.Context) {
	userID := c.GetUint("userID")
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的任务ID"))
		return
	}

	task, err := h.service.Complete(userID, uint(taskID))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(task))
}

func (h *TaskHandler) Restore(c *gin.Context) {
	userID := c.GetUint("userID")
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的任务ID"))
		return
	}

	task, err := h.service.Restore(userID, uint(taskID))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(task))
}
