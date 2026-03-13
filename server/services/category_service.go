package services

import (
	"errors"

	"todo-server/models"

	"gorm.io/gorm"
)

type CategoryService struct {
	db *gorm.DB
}

func NewCategoryService(db *gorm.DB) *CategoryService {
	return &CategoryService{db: db}
}

func (s *CategoryService) Create(userID uint, req *models.CreateCategoryRequest) (*models.Category, error) {
	// Check duplicate name
	var existing models.Category
	if err := s.db.Where("user_id = ? AND name = ?", userID, req.Name).First(&existing).Error; err == nil {
		return nil, errors.New("分类名称已存在")
	}

	category := &models.Category{
		UserID: userID,
		Name:   req.Name,
		Color:  req.Color,
	}

	if err := s.db.Create(category).Error; err != nil {
		return nil, err
	}
	return category, nil
}

func (s *CategoryService) List(userID uint) ([]models.Category, error) {
	var categories []models.Category
	err := s.db.Where("user_id = ?", userID).Order("is_default DESC, created_at ASC").Find(&categories).Error
	return categories, err
}

func (s *CategoryService) Update(userID, categoryID uint, req *models.UpdateCategoryRequest) (*models.Category, error) {
	var category models.Category
	if err := s.db.Where("id = ? AND user_id = ?", categoryID, userID).First(&category).Error; err != nil {
		return nil, errors.New("分类不存在")
	}

	if category.IsDefault {
		return nil, errors.New("默认分类不可编辑")
	}

	updates := map[string]interface{}{}
	if req.Name != nil {
		// Check duplicate
		var existing models.Category
		if err := s.db.Where("user_id = ? AND name = ? AND id != ?", userID, *req.Name, categoryID).First(&existing).Error; err == nil {
			return nil, errors.New("分类名称已存在")
		}
		updates["name"] = *req.Name
	}
	if req.Color != nil {
		updates["color"] = *req.Color
	}

	if err := s.db.Model(&category).Updates(updates).Error; err != nil {
		return nil, err
	}

	s.db.First(&category, categoryID)
	return &category, nil
}

func (s *CategoryService) Delete(userID, categoryID uint) error {
	var category models.Category
	if err := s.db.Where("id = ? AND user_id = ?", categoryID, userID).First(&category).Error; err != nil {
		return errors.New("分类不存在")
	}

	if category.IsDefault {
		return errors.New("默认分类不可删除")
	}

	// Move tasks to default category
	var defaultCategory models.Category
	if err := s.db.Where("user_id = ? AND is_default = ?", userID, true).First(&defaultCategory).Error; err == nil {
		s.db.Model(&models.Task{}).Where("category_id = ? AND user_id = ?", categoryID, userID).
			Update("category_id", defaultCategory.ID)
	}

	return s.db.Delete(&category).Error
}
