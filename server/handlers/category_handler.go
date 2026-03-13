package handlers

import (
	"net/http"
	"strconv"

	"todo-server/models"
	"todo-server/services"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	service *services.CategoryService
}

func NewCategoryHandler(service *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

func (h *CategoryHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")

	var req models.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	category, err := h.service.Create(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(category))
}

func (h *CategoryHandler) List(c *gin.Context) {
	userID := c.GetUint("userID")

	categories, err := h.service.List(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(models.ErrCodeInternal, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(categories))
}

func (h *CategoryHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	categoryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的分类ID"))
		return
	}

	var req models.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	category, err := h.service.Update(userID, uint(categoryID), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(category))
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userID")
	categoryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "无效的分类ID"))
		return
	}

	if err := h.service.Delete(userID, uint(categoryID)); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(nil))
}
