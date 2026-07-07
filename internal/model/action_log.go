package model

import "time"

type ActionLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     *uint     `gorm:"index" json:"user_id,omitempty"`
	User       *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	UserName   string    `gorm:"size:255;not null" json:"user_name"`
	ActionType string    `gorm:"size:100;not null" json:"action_type"`
	EntityType string    `gorm:"size:100;not null" json:"entity_type"`
	EntityID   uint      `gorm:"index;not null" json:"entity_id"`
	OldValue   string    `gorm:"type:text" json:"old_value,omitempty"` // JSON string
	NewValue   string    `gorm:"type:text" json:"new_value,omitempty"` // JSON string
	Timestamp  time.Time `gorm:"index;not null" json:"timestamp"`
	IPAddress  string    `gorm:"size:45" json:"ip_address,omitempty"`
}

func (ActionLog) TableName() string { return "action_logs" }
