package repository

import (

	"github.com/angel/vapt-management-system/internal/model"
	"gorm.io/gorm"
)

type ChecklistRepository struct {
	db *gorm.DB
}

func NewChecklistRepository(db *gorm.DB) *ChecklistRepository {
	return &ChecklistRepository{db: db}
}

func (r *ChecklistRepository) List() ([]model.TaskChecklist, error) {
	var items []model.TaskChecklist
	err := r.db.Order("id asc").Find(&items).Error
	return items, err
}

func (r *ChecklistRepository) GetByID(id uint) (*model.TaskChecklist, error) {
	var item model.TaskChecklist
	err := r.db.First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}	