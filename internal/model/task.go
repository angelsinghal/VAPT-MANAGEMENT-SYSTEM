package model

import (
	"time"

	"gorm.io/gorm"
)

type AuditTask struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`
	Title              string         `gorm:"size:255;not null" json:"title"`
	Description        string         `gorm:"type:text" json:"description"`
	Scope              string         `gorm:"type:text" json:"scope"`
	Priority           string         `gorm:"size:50;not null" json:"priority"` // LOW, MEDIUM, HIGH, CRITICAL
	Status             string         `gorm:"size:50;not null" json:"status"`   // ASSIGNED, IN_PROGRESS, UNDER_REVIEW, CHANGES_REQUESTED, REVIEWED, COMPLETED
	DueDate            *time.Time     `json:"due_date,omitempty"`
	AssignedAuditorID  *uint          `gorm:"index" json:"assigned_auditor_id,omitempty"`
	AssignedAuditorName string        `gorm:"size:255" json:"assigned_auditor_name,omitempty"`
	AssignedReviewerID *uint          `gorm:"index" json:"assigned_reviewer_id,omitempty"`
	AssignedReviewerName   string     `gorm:"size:255" json:"assigned_reviewer_name,omitempty"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

func (AuditTask) TableName() string { return "tasks" }
