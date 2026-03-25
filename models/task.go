package models

import (
	"time"

	"gorm.io/gorm"
)

type Task struct {
	gorm.Model
	Title       string    `gorm:"index;not null" json:"title"`
	Description string    `json:"description"`
	Status      bool      `gorm:"default:'true'" json:"status"`
	DueDate     time.Time `gorm:"index" json:"due_date"`
	RemindAt    time.Time `gorm:"index" json:"remind_at"`
	UserID      uint      `gorm:"index" json:"user_id"`
}

func (t *Task) GetInfo() (d map[string]any) {
	d = map[string]any{
		"title": t.Title,
	}
	return
}
