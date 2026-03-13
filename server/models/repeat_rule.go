package models

import (
	"time"
)

const (
	RepeatTypeDaily   = "daily"
	RepeatTypeWeekly  = "weekly"
	RepeatTypeMonthly = "monthly"
	RepeatTypeCustom  = "custom"
)

type RepeatRule struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	TaskID       uint      `gorm:"uniqueIndex;not null" json:"task_id"`
	RepeatType   string    `gorm:"size:20;not null" json:"repeat_type"`
	RepeatConfig string    `gorm:"size:255" json:"repeat_config"` // JSON config: {"interval": 2, "unit": "day", "weekdays": [1,3,5], "day_of_month": 15}
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateRepeatRuleRequest struct {
	RepeatType   string `json:"repeat_type" binding:"required,oneof=daily weekly monthly custom"`
	RepeatConfig string `json:"repeat_config"`
}

type UpdateRepeatRuleRequest struct {
	RepeatType   *string `json:"repeat_type" binding:"omitempty,oneof=daily weekly monthly custom"`
	RepeatConfig *string `json:"repeat_config"`
	IsActive     *bool   `json:"is_active"`
}
