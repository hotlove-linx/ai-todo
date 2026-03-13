package models

import (
	"time"
)

const (
	ReminderStatusPending  = "pending"
	ReminderStatusFired    = "fired"
	ReminderStatusIgnored  = "ignored"
)

type Reminder struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	TaskID     uint      `gorm:"index;not null" json:"task_id"`
	RemindTime time.Time `gorm:"not null" json:"remind_time"`
	Status     string    `gorm:"size:20;default:pending" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateReminderRequest struct {
	RemindTime time.Time `json:"remind_time" binding:"required"`
}

type UpdateReminderRequest struct {
	RemindTime *time.Time `json:"remind_time"`
	Status     *string    `json:"status" binding:"omitempty,oneof=pending fired ignored"`
}
