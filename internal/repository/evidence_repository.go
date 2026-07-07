package repository

import (
	"errors"

	"github.com/angel/vapt-management-system/internal/model"
	"gorm.io/gorm"
)

type EvidenceRepository struct {
	db *gorm.DB
}

func NewEvidenceRepository(db *gorm.DB) *EvidenceRepository {
	return &EvidenceRepository{db: db}
}

func (r *EvidenceRepository) Create(proof *model.Evidence) error {
	return r.db.Create(proof).Error
}

func (r *EvidenceRepository) GetByID(id uint) (*model.Evidence, error) {
	var proof model.Evidence
	err := r.db.Preload("FileMetadata").Preload("UploadedByUser").First(&proof, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &proof, err
}

func (r *EvidenceRepository) ListByChecklistID(checklistID uint) ([]model.Evidence, error) {
	var proofs []model.Evidence
	err := r.db.Preload("FileMetadata").Preload("UploadedByUser").Where("checklist_id = ?", checklistID).Find(&proofs).Error
	return proofs, err
}

func (r *EvidenceRepository) ListByTaskID(taskID uint) ([]model.Evidence, error) {
	var proofs []model.Evidence
	err := r.db.Preload("FileMetadata").Preload("UploadedByUser").Preload("Checklist").Where("task_id = ?", taskID).Find(&proofs).Error
	return proofs, err
}

func (r *EvidenceRepository) Delete(id uint) error {
	return r.db.Delete(&model.Evidence{}, id).Error
}

func (r *EvidenceRepository) CountAll() (int64, error) {
	var count int64
	err := r.db.Model(&model.Evidence{}).Count(&count).Error
	return count, err
}
