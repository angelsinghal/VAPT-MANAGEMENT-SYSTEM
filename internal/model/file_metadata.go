package model

import "time"

type FileMetadata struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	FileName         string    `gorm:"size:255;not null" json:"file_name"`
	OriginalFileName string    `gorm:"size:255;not null" json:"original_file_name"`
	FilePath         string    `gorm:"size:500;not null" json:"file_path"`
	FileType         string    `gorm:"size:100;not null" json:"file_type"`
	FileSize         int64     `gorm:"not null" json:"file_size"`
	CreatedAt        time.Time `json:"created_at"`
}

func (FileMetadata) TableName() string { return "file_metadata" }
