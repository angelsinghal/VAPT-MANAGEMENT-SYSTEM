package repository

import (
	"errors"

	"github.com/angel/vapt-management-system/internal/model"
	"gorm.io/gorm"
)

type FileMetadataRepository struct {
	db *gorm.DB
}

func NewFileMetadataRepository(db *gorm.DB) *FileMetadataRepository {
	return &FileMetadataRepository{db: db}
}

func (r *FileMetadataRepository) Create(meta *model.FileMetadata) error {
	return r.db.Create(meta).Error
}

func (r *FileMetadataRepository) GetByID(id uint) (*model.FileMetadata, error) {
	var meta model.FileMetadata
	err := r.db.Preload("UploadedByUser").First(&meta, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &meta, err
}

func (r *FileMetadataRepository) Delete(id uint) error {
	return r.db.Delete(&model.FileMetadata{}, id).Error
}
