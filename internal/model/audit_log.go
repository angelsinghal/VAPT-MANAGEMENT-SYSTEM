package model

import "time"

type AuditLog struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"index;not null" json:"user_id"`
	Action      string    `gorm:"size:255;not null" json:"action"`
	EntityType  string    `gorm:"size:100;not null" json:"entity_type"`
	EntityID    uint      `gorm:"index;not null" json:"entity_id"`
	Timestamp   time.Time `gorm:"index;not null" json:"timestamp"`
}

func (AuditLog) TableName() string { return "audit_logs" }
