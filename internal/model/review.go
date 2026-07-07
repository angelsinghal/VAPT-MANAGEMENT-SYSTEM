package model

import "time"

type Review struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	TaskID      uint      `gorm:"index;not null" json:"task_id"`
	ReviewerID  uint      `gorm:"index;not null" json:"reviewer_id"`
	Comments    string    `gorm:"type:text" json:"comments"`
	UpdatedAt  time.Time `json:"updated_at"`
	CreatedAt   time.Time `json:"created_at"`
}

func (Review) TableName() string { return "reviews" }
