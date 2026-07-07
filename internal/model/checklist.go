package model

import "time"

type TaskChecklist struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Name string `gorm:"size:255;not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}


func (TaskChecklist) TableName() string { return "task_checklists" }
