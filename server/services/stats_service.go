package services

import (
	"time"

	"todo-server/models"

	"gorm.io/gorm"
)

type StatsService struct {
	db *gorm.DB
}

func NewStatsService(db *gorm.DB) *StatsService {
	return &StatsService{db: db}
}

type OverviewStats struct {
	TotalTasks     int64   `json:"total_tasks"`
	CompletedTasks int64   `json:"completed_tasks"`
	PendingTasks   int64   `json:"pending_tasks"`
	OverdueTasks   int64   `json:"overdue_tasks"`
	CompletionRate float64 `json:"completion_rate"`
	TodayCompleted int64   `json:"today_completed"`
	TodayCreated   int64   `json:"today_created"`
	WeekCompleted  int64   `json:"week_completed"`
	MonthCompleted int64   `json:"month_completed"`
}

type CategoryStats struct {
	CategoryID     uint    `json:"category_id"`
	CategoryName   string  `json:"category_name"`
	CategoryColor  string  `json:"category_color"`
	TotalTasks     int64   `json:"total_tasks"`
	CompletedTasks int64   `json:"completed_tasks"`
	CompletionRate float64 `json:"completion_rate"`
}

type TrendItem struct {
	Date           string `json:"date"`
	CompletedCount int64  `json:"completed_count"`
	CreatedCount   int64  `json:"created_count"`
}

type PriorityStats struct {
	Priority       int     `json:"priority"`
	PriorityName   string  `json:"priority_name"`
	TotalTasks     int64   `json:"total_tasks"`
	CompletedTasks int64   `json:"completed_tasks"`
	CompletionRate float64 `json:"completion_rate"`
}

func (s *StatsService) GetOverview(userID uint) (*OverviewStats, error) {
	stats := &OverviewStats{}
	base := s.db.Model(&models.Task{}).Where("user_id = ? AND is_deleted = ?", userID, false)

	base.Count(&stats.TotalTasks)
	base.Where("status = ?", models.TaskStatusCompleted).Count(&stats.CompletedTasks)
	stats.PendingTasks = stats.TotalTasks - stats.CompletedTasks

	if stats.TotalTasks > 0 {
		stats.CompletionRate = float64(stats.CompletedTasks) / float64(stats.TotalTasks) * 100
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Overdue
	s.db.Model(&models.Task{}).Where("user_id = ? AND is_deleted = ? AND status = ? AND due_time IS NOT NULL AND due_time < ?",
		userID, false, models.TaskStatusPending, now).Count(&stats.OverdueTasks)

	// Today completed
	s.db.Model(&models.Task{}).Where("user_id = ? AND is_deleted = ? AND status = ? AND completed_at >= ?",
		userID, false, models.TaskStatusCompleted, today).Count(&stats.TodayCompleted)

	// Today created
	s.db.Model(&models.Task{}).Where("user_id = ? AND is_deleted = ? AND created_at >= ?",
		userID, false, today).Count(&stats.TodayCreated)

	// Week completed
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	weekStart := time.Date(now.Year(), now.Month(), now.Day()-weekday+1, 0, 0, 0, 0, now.Location())
	s.db.Model(&models.Task{}).Where("user_id = ? AND is_deleted = ? AND status = ? AND completed_at >= ?",
		userID, false, models.TaskStatusCompleted, weekStart).Count(&stats.WeekCompleted)

	// Month completed
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	s.db.Model(&models.Task{}).Where("user_id = ? AND is_deleted = ? AND status = ? AND completed_at >= ?",
		userID, false, models.TaskStatusCompleted, monthStart).Count(&stats.MonthCompleted)

	return stats, nil
}

func (s *StatsService) GetCategoryStats(userID uint) ([]CategoryStats, error) {
	var categories []models.Category
	s.db.Where("user_id = ?", userID).Find(&categories)

	var result []CategoryStats
	for _, cat := range categories {
		cs := CategoryStats{
			CategoryID:    cat.ID,
			CategoryName:  cat.Name,
			CategoryColor: cat.Color,
		}

		s.db.Model(&models.Task{}).Where("user_id = ? AND category_id = ? AND is_deleted = ?",
			userID, cat.ID, false).Count(&cs.TotalTasks)
		s.db.Model(&models.Task{}).Where("user_id = ? AND category_id = ? AND is_deleted = ? AND status = ?",
			userID, cat.ID, false, models.TaskStatusCompleted).Count(&cs.CompletedTasks)

		if cs.TotalTasks > 0 {
			cs.CompletionRate = float64(cs.CompletedTasks) / float64(cs.TotalTasks) * 100
		}

		result = append(result, cs)
	}
	return result, nil
}

func (s *StatsService) GetTrend(userID uint, days int) ([]TrendItem, error) {
	if days <= 0 {
		days = 7
	}

	now := time.Now()
	var result []TrendItem

	for i := days - 1; i >= 0; i-- {
		date := time.Date(now.Year(), now.Month(), now.Day()-i, 0, 0, 0, 0, now.Location())
		nextDate := date.Add(24 * time.Hour)
		dateStr := date.Format("2006-01-02")

		item := TrendItem{Date: dateStr}

		s.db.Model(&models.Task{}).Where("user_id = ? AND is_deleted = ? AND status = ? AND completed_at >= ? AND completed_at < ?",
			userID, false, models.TaskStatusCompleted, date, nextDate).Count(&item.CompletedCount)
		s.db.Model(&models.Task{}).Where("user_id = ? AND is_deleted = ? AND created_at >= ? AND created_at < ?",
			userID, false, date, nextDate).Count(&item.CreatedCount)

		result = append(result, item)
	}
	return result, nil
}

func (s *StatsService) GetPriorityStats(userID uint) ([]PriorityStats, error) {
	priorityNames := map[int]string{
		0: "紧急",
		1: "高优先级",
		2: "普通",
		3: "低优先级",
	}

	var result []PriorityStats
	for p := 0; p <= 3; p++ {
		ps := PriorityStats{
			Priority:     p,
			PriorityName: priorityNames[p],
		}

		s.db.Model(&models.Task{}).Where("user_id = ? AND priority = ? AND is_deleted = ?",
			userID, p, false).Count(&ps.TotalTasks)
		s.db.Model(&models.Task{}).Where("user_id = ? AND priority = ? AND is_deleted = ? AND status = ?",
			userID, p, false, models.TaskStatusCompleted).Count(&ps.CompletedTasks)

		if ps.TotalTasks > 0 {
			ps.CompletionRate = float64(ps.CompletedTasks) / float64(ps.TotalTasks) * 100
		}

		result = append(result, ps)
	}
	return result, nil
}
