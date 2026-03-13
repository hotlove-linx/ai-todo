package handlers

import (
	"net/http"

	"todo-server/models"
	"todo-server/services"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *services.AuthService
}

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	user, err := h.service.Register(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(models.UserInfo{
		ID:       user.ID,
		Username: user.Username,
	}))
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := h.service.Login(&req)
	if err != nil {
		code := http.StatusUnauthorized
		errCode := models.ErrCodeUnauthorized
		if err.Error() == "账号已被锁定，请15分钟后再试" {
			code = http.StatusTooManyRequests
			errCode = models.ErrCodeTooManyRequests
		}
		c.JSON(code, models.ErrorResponse(errCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(resp))
}

func (h *AuthHandler) Logout(c *gin.Context) {
	// JWT is stateless; client should discard the token
	c.JSON(http.StatusOK, models.SuccessResponse(nil))
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID := c.GetUint("userID")

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	if err := h.service.ChangePassword(userID, &req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(models.ErrCodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(nil))
}
