package model

import "time"

type Notification struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index;not null" json:"user_id"`
	User       *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Event      string    `gorm:"size:100;not null" json:"event"`
	Payload    string    `gorm:"type:text;not null" json:"payload"`
	Status     string    `gorm:"size:50;default:'QUEUED';not null" json:"status"` // QUEUED, PROCESSING, SENT, FAILED
	RetryCount int       `gorm:"default:0" json:"retry_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Notification) TableName() string { return "notifications" }
