package models

import (
	"time"
)

// Priority levels
const (
	PriorityUrgent = 0 // P0
	PriorityHigh   = 1 // P1
	PriorityNormal = 2 // P2
	PriorityLow    = 3 // P3
)

// Task status
const (
	TaskStatusPending   = "pending"
	TaskStatusCompleted = "completed"
)

type Task struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	UserID      uint       `gorm:"index;not null" json:"user_id"`
	Title       string     `gorm:"size:100;not null" json:"title"`
	Description string     `gorm:"size:500" json:"description"`
	CategoryID  *uint      `gorm:"index" json:"category_id"`
	Priority    int        `gorm:"default:2" json:"priority"`
	Status      string     `gorm:"size:20;default:pending" json:"status"`
	DueTime     *time.Time `json:"due_time"`
	IsDeleted   bool       `gorm:"default:false;index" json:"is_deleted"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Category *Category  `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Reminders []Reminder `gorm:"foreignKey:TaskID" json:"reminders,omitempty"`
	RepeatRule *RepeatRule `gorm:"foreignKey:TaskID" json:"repeat_rule,omitempty"`
}

type CreateTaskRequest struct {
	Title       string     `json:"title" binding:"required,min=1,max=100"`
	Description string     `json:"description" binding:"max=500"`
	CategoryID  *uint      `json:"category_id"`
	Priority    *int       `json:"priority" binding:"omitempty,min=0,max=3"`
	DueTime     *time.Time `json:"due_time"`
}

type UpdateTaskRequest struct {
	Title       *string    `json:"title" binding:"omitempty,min=1,max=100"`
	Description *string    `json:"description" binding:"omitempty,max=500"`
	CategoryID  *uint      `json:"category_id"`
	Priority    *int       `json:"priority" binding:"omitempty,min=0,max=3"`
	DueTime     *time.Time `json:"due_time"`
	Status      *string    `json:"status" binding:"omitempty,oneof=pending completed"`
}

type TaskListRequest struct {
	Status     string `form:"status"`        // all, pending, completed, deleted
	CategoryID *uint  `form:"category_id"`
	Priority   *int   `form:"priority"`
	TimeRange  string `form:"time_range"`     // today, week, month
	StartDate  string `form:"start_date"`
	EndDate    string `form:"end_date"`
	SortBy     string `form:"sort_by"`        // created_at, due_time, priority
	SortOrder  string `form:"sort_order"`     // asc, desc
	Search     string `form:"search"`
	Page       int    `form:"page,default=1"`
	PageSize   int    `form:"page_size,default=20"`
}

type TaskListResponse struct {
	Tasks    []Task `json:"tasks"`
	Total    int64  `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}
