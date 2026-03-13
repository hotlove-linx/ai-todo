package handlers

import (
	"net/http"
	"strconv"

	"todo-server/models"
	"todo-server/services"

	"github.com/gin-gonic/gin"
)

type RepeatRuleHandler struct {
	service *services.RepeatRuleService
}

func NewRepeatRuleHandler(service *services.RepeatRuleService) *RepeatRuleHandler {
	return &RepeatRuleHandler{service: service}
}

func (h *RepeatRuleHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的任务ID"))
		return
	}

	var req models.CreateRepeatRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	rule, err := h.service.Create(userID, uint(taskID), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(rule))
}

func (h *RepeatRuleHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	ruleID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的规则ID"))
		return
	}

	var req models.UpdateRepeatRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	rule, err := h.service.Update(userID, uint(ruleID), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(rule))
}

func (h *RepeatRuleHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userID")
	ruleID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的规则ID"))
		return
	}

	if err := h.service.Delete(userID, uint(ruleID)); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(nil))
}
