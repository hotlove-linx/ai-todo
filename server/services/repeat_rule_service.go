package services

import (
	"errors"

	"todo-server/models"

	"gorm.io/gorm"
)

type RepeatRuleService struct {
	db *gorm.DB
}

func NewRepeatRuleService(db *gorm.DB) *RepeatRuleService {
	return &RepeatRuleService{db: db}
}

func (s *RepeatRuleService) Create(userID, taskID uint, req *models.CreateRepeatRuleRequest) (*models.RepeatRule, error) {
	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return nil, errors.New("任务不存在")
	}

	// Check if rule already exists
	var existing models.RepeatRule
	if err := s.db.Where("task_id = ?", taskID).First(&existing).Error; err == nil {
		return nil, errors.New("该任务已有重复规则，请更新而非创建")
	}

	rule := &models.RepeatRule{
		TaskID:       taskID,
		RepeatType:   req.RepeatType,
		RepeatConfig: req.RepeatConfig,
		IsActive:     true,
	}

	if err := s.db.Create(rule).Error; err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *RepeatRuleService) Update(userID, ruleID uint, req *models.UpdateRepeatRuleRequest) (*models.RepeatRule, error) {
	var rule models.RepeatRule
	if err := s.db.First(&rule, ruleID).Error; err != nil {
		return nil, errors.New("重复规则不存在")
	}

	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", rule.TaskID, userID).First(&task).Error; err != nil {
		return nil, errors.New("无权操作")
	}

	updates := map[string]interface{}{}
	if req.RepeatType != nil {
		updates["repeat_type"] = *req.RepeatType
	}
	if req.RepeatConfig != nil {
		updates["repeat_config"] = *req.RepeatConfig
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}

	if err := s.db.Model(&rule).Updates(updates).Error; err != nil {
		return nil, err
	}

	s.db.First(&rule, ruleID)
	return &rule, nil
}

func (s *RepeatRuleService) Delete(userID, ruleID uint) error {
	var rule models.RepeatRule
	if err := s.db.First(&rule, ruleID).Error; err != nil {
		return errors.New("重复规则不存在")
	}

	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", rule.TaskID, userID).First(&task).Error; err != nil {
		return errors.New("无权操作")
	}

	return s.db.Delete(&rule).Error
}
