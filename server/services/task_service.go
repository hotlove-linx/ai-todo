package services

import (
	"errors"
	"time"

	"todo-server/models"

	"gorm.io/gorm"
)

type TaskService struct {
	db *gorm.DB
}

func NewTaskService(db *gorm.DB) *TaskService {
	return &TaskService{db: db}
}

func (s *TaskService) Create(userID uint, req *models.CreateTaskRequest) (*models.Task, error) {
	task := &models.Task{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		CategoryID:  req.CategoryID,
		Priority:    models.PriorityNormal,
		Status:      models.TaskStatusPending,
		DueTime:     req.DueTime,
	}
	if req.Priority != nil {
		task.Priority = *req.Priority
	}

	if err := s.db.Create(task).Error; err != nil {
		return nil, err
	}

	s.db.Preload("Category").First(task, task.ID)
	return task, nil
}

func (s *TaskService) GetByID(userID, taskID uint) (*models.Task, error) {
	var task models.Task
	err := s.db.Preload("Category").Preload("Reminders").Preload("RepeatRule").
		Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error
	if err != nil {
		return nil, errors.New("任务不存在")
	}
	return &task, nil
}

func (s *TaskService) List(userID uint, req *models.TaskListRequest) (*models.TaskListResponse, error) {
	query := s.db.Model(&models.Task{}).Where("user_id = ?", userID)

	// Status filter
	switch req.Status {
	case "pending":
		query = query.Where("status = ? AND is_deleted = ?", models.TaskStatusPending, false)
	case "completed":
		query = query.Where("status = ? AND is_deleted = ?", models.TaskStatusCompleted, false)
	case "deleted":
		query = query.Where("is_deleted = ?", true)
	case "all":
		// no filter
	default:
		query = query.Where("is_deleted = ?", false)
	}

	// Category filter
	if req.CategoryID != nil {
		query = query.Where("category_id = ?", *req.CategoryID)
	}

	// Priority filter
	if req.Priority != nil {
		query = query.Where("priority = ?", *req.Priority)
	}

	// Time range filter
	now := time.Now()
	switch req.TimeRange {
	case "today":
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		end := start.Add(24 * time.Hour)
		query = query.Where("created_at >= ? AND created_at < ?", start, end)
	case "week":
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		start := time.Date(now.Year(), now.Month(), now.Day()-weekday+1, 0, 0, 0, 0, now.Location())
		end := start.Add(7 * 24 * time.Hour)
		query = query.Where("created_at >= ? AND created_at < ?", start, end)
	case "month":
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		end := start.AddDate(0, 1, 0)
		query = query.Where("created_at >= ? AND created_at < ?", start, end)
	}

	// Custom date range
	if req.StartDate != "" {
		query = query.Where("created_at >= ?", req.StartDate)
	}
	if req.EndDate != "" {
		query = query.Where("created_at <= ?", req.EndDate)
	}

	// Search
	if req.Search != "" {
		query = query.Where("title LIKE ?", "%"+req.Search+"%")
	}

	// Count total
	var total int64
	query.Count(&total)

	// Sort
	sortBy := "created_at"
	sortOrder := "DESC"
	switch req.SortBy {
	case "due_time":
		sortBy = "due_time"
		sortOrder = "ASC"
	case "priority":
		sortBy = "priority"
		sortOrder = "ASC"
	case "created_at":
		sortBy = "created_at"
	}
	if req.SortOrder == "asc" {
		sortOrder = "ASC"
	} else if req.SortOrder == "desc" {
		sortOrder = "DESC"
	}
	query = query.Order(sortBy + " " + sortOrder)

	// Pagination
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var tasks []models.Task
	err := query.Preload("Category").Offset(offset).Limit(pageSize).Find(&tasks).Error
	if err != nil {
		return nil, err
	}

	return &models.TaskListResponse{
		Tasks:    tasks,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *TaskService) Update(userID, taskID uint, req *models.UpdateTaskRequest) (*models.Task, error) {
	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return nil, errors.New("任务不存在")
	}

	updates := map[string]interface{}{}
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.CategoryID != nil {
		updates["category_id"] = *req.CategoryID
	}
	if req.Priority != nil {
		updates["priority"] = *req.Priority
	}
	if req.DueTime != nil {
		updates["due_time"] = *req.DueTime
	}
	if req.Status != nil {
		updates["status"] = *req.Status
		if *req.Status == models.TaskStatusCompleted {
			now := time.Now()
			updates["completed_at"] = &now
		}
	}

	if err := s.db.Model(&task).Updates(updates).Error; err != nil {
		return nil, err
	}

	s.db.Preload("Category").First(&task, taskID)
	return &task, nil
}

func (s *TaskService) Delete(userID, taskID uint) error {
	result := s.db.Model(&models.Task{}).
		Where("id = ? AND user_id = ?", taskID, userID).
		Update("is_deleted", true)
	if result.RowsAffected == 0 {
		return errors.New("任务不存在")
	}
	return result.Error
}

func (s *TaskService) Complete(userID, taskID uint) (*models.Task, error) {
	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return nil, errors.New("任务不存在")
	}

	now := time.Now()
	if err := s.db.Model(&task).Updates(map[string]interface{}{
		"status":       models.TaskStatusCompleted,
		"completed_at": &now,
	}).Error; err != nil {
		return nil, err
	}

	s.db.Preload("Category").First(&task, taskID)
	return &task, nil
}

func (s *TaskService) Restore(userID, taskID uint) (*models.Task, error) {
	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return nil, errors.New("任务不存在")
	}

	updates := map[string]interface{}{}
	if task.IsDeleted {
		updates["is_deleted"] = false
	} else if task.Status == models.TaskStatusCompleted {
		updates["status"] = models.TaskStatusPending
		updates["completed_at"] = nil
	}

	if err := s.db.Model(&task).Updates(updates).Error; err != nil {
		return nil, err
	}

	s.db.Preload("Category").First(&task, taskID)
	return &task, nil
}
