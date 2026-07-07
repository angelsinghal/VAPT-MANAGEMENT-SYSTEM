package model

import (
    "time"
    "gorm.io/gorm"
)

type Evidence struct {
    ID uint `gorm:"primaryKey" json:"id"`
    TaskID uint `gorm:"index;not null" json:"task_id"`
    ChecklistID *uint `gorm:"index" json:"checklist_id,omitempty"`
    FileMetadataID uint `gorm:"index;not null" json:"file_metadata_id"`
    UploadedBy uint `gorm:"index;not null" json:"uploaded_by"`
    CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
    UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (Evidence) TableName() string { return "evidence" }
