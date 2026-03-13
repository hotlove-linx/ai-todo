package services

import (
	"errors"
	"time"

	"todo-server/config"
	"todo-server/models"
	"todo-server/utils"

	"gorm.io/gorm"
)

type AuthService struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewAuthService(db *gorm.DB, cfg *config.Config) *AuthService {
	return &AuthService{db: db, cfg: cfg}
}

func (s *AuthService) Register(req *models.RegisterRequest) (*models.User, error) {
	if !utils.ValidateUsername(req.Username) {
		return nil, errors.New("用户名需要4-20个字符，仅支持字母、数字和下划线")
	}
	if !utils.ValidatePassword(req.Password) {
		return nil, errors.New("密码需要8-32个字符，且包含字母和数字")
	}

	var existing models.User
	if err := s.db.Where("username = ?", req.Username).First(&existing).Error; err == nil {
		return nil, errors.New("用户名已存在")
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}

	user := &models.User{
		Username:     req.Username,
		PasswordHash: hash,
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, errors.New("注册失败")
	}

	// Create default category for new user
	defaultCategory := &models.Category{
		UserID:    user.ID,
		Name:      "默认",
		Color:     "#1890ff",
		IsDefault: true,
	}
	s.db.Create(defaultCategory)

	return user, nil
}

func (s *AuthService) Login(req *models.LoginRequest) (*models.LoginResponse, error) {
	var user models.User
	if err := s.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		return nil, errors.New("用户名不存在")
	}

	// Check if account is locked
	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		return nil, errors.New("账号已被锁定，请15分钟后再试")
	}

	// Reset lock if expired
	if user.LockedUntil != nil && user.LockedUntil.Before(time.Now()) {
		s.db.Model(&user).Updates(map[string]interface{}{
			"login_attempts": 0,
			"locked_until":   nil,
		})
		user.LoginAttempts = 0
	}

	if !utils.CheckPassword(req.Password, user.PasswordHash) {
		attempts := user.LoginAttempts + 1
		updates := map[string]interface{}{"login_attempts": attempts}
		if attempts >= 5 {
			lockUntil := time.Now().Add(15 * time.Minute)
			updates["locked_until"] = lockUntil
		}
		s.db.Model(&user).Updates(updates)
		return nil, errors.New("密码错误")
	}

	// Reset login attempts on success
	s.db.Model(&user).Updates(map[string]interface{}{
		"login_attempts": 0,
		"locked_until":   nil,
	})

	// Determine token expiry based on remember_days
	expiry := s.cfg.JWT.DefaultExpiry
	switch req.RememberDays {
	case 7:
		expiry = 7 * 24 * time.Hour
	case 14:
		expiry = 14 * 24 * time.Hour
	case 30:
		expiry = 30 * 24 * time.Hour
	}

	token, expiresAt, err := utils.GenerateToken(user.ID, user.Username, s.cfg.JWT.Secret, expiry)
	if err != nil {
		return nil, errors.New("生成令牌失败")
	}

	return &models.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User: models.UserInfo{
			ID:       user.ID,
			Username: user.Username,
		},
	}, nil
}

func (s *AuthService) ChangePassword(userID uint, req *models.ChangePasswordRequest) error {
	if !utils.ValidatePassword(req.NewPassword) {
		return errors.New("新密码需要8-32个字符，且包含字母和数字")
	}

	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("用户不存在")
	}

	if !utils.CheckPassword(req.OldPassword, user.PasswordHash) {
		return errors.New("原密码错误")
	}

	hash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return errors.New("密码加密失败")
	}

	return s.db.Model(&user).Update("password_hash", hash).Error
}
