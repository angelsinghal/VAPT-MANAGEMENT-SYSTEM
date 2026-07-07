package model

import (
	"time"

	"gorm.io/gorm"
)

type Report struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	TaskID          uint           `gorm:"index;not null" json:"task_id"`
	Summary         string         `gorm:"type:text" json:"summary"`
	Findings        string         `gorm:"type:text" json:"findings"`
	Recommendations string         `gorm:"type:text" json:"recommendations"`
	GeneratedBy     uint           `gorm:"index;not null" json:"generated_by"`
	FileMetadataID  *uint          `gorm:"index" json:"file_metadata_id,omitempty"`
	FileMetadata    *FileMetadata  `gorm:"foreignKey:FileMetadataID" json:"file_metadata,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Report) TableName() string { return "reports" }
