package services

import (
	"errors"
	"time"

	"todo-server/models"

	"gorm.io/gorm"
)

type ReminderService struct {
	db *gorm.DB
}

func NewReminderService(db *gorm.DB) *ReminderService {
	return &ReminderService{db: db}
}

func (s *ReminderService) Create(userID, taskID uint, req *models.CreateReminderRequest) (*models.Reminder, error) {
	// Verify task belongs to user
	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return nil, errors.New("任务不存在")
	}

	// Check reminder count (max 3)
	var count int64
	s.db.Model(&models.Reminder{}).Where("task_id = ?", taskID).Count(&count)
	if count >= 3 {
		return nil, errors.New("每个任务最多设置3个提醒")
	}

	reminder := &models.Reminder{
		TaskID:     taskID,
		RemindTime: req.RemindTime,
		Status:     models.ReminderStatusPending,
	}

	if err := s.db.Create(reminder).Error; err != nil {
		return nil, err
	}
	return reminder, nil
}

func (s *ReminderService) ListByTask(userID, taskID uint) ([]models.Reminder, error) {
	// Verify task belongs to user
	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return nil, errors.New("任务不存在")
	}

	var reminders []models.Reminder
	err := s.db.Where("task_id = ?", taskID).Order("remind_time ASC").Find(&reminders).Error
	return reminders, err
}

func (s *ReminderService) Update(userID, reminderID uint, req *models.UpdateReminderRequest) (*models.Reminder, error) {
	var reminder models.Reminder
	if err := s.db.First(&reminder, reminderID).Error; err != nil {
		return nil, errors.New("提醒不存在")
	}

	// Verify ownership
	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", reminder.TaskID, userID).First(&task).Error; err != nil {
		return nil, errors.New("无权操作此提醒")
	}

	updates := map[string]interface{}{}
	if req.RemindTime != nil {
		updates["remind_time"] = *req.RemindTime
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}

	if err := s.db.Model(&reminder).Updates(updates).Error; err != nil {
		return nil, err
	}

	s.db.First(&reminder, reminderID)
	return &reminder, nil
}

func (s *ReminderService) Delete(userID, reminderID uint) error {
	var reminder models.Reminder
	if err := s.db.First(&reminder, reminderID).Error; err != nil {
		return errors.New("提醒不存在")
	}

	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", reminder.TaskID, userID).First(&task).Error; err != nil {
		return errors.New("无权操作此提醒")
	}

	return s.db.Delete(&reminder).Error
}

func (s *ReminderService) GetPending(userID uint) ([]models.Reminder, error) {
	var reminders []models.Reminder
	err := s.db.Joins("JOIN tasks ON tasks.id = reminders.task_id").
		Where("tasks.user_id = ? AND reminders.status = ? AND reminders.remind_time <= ?",
			userID, models.ReminderStatusPending, time.Now()).
		Find(&reminders).Error
	return reminders, err
}
