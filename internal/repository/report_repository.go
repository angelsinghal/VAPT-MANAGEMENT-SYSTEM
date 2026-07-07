package repository

import (
	"errors"

	"github.com/angel/vapt-management-system/internal/model"
	"gorm.io/gorm"
)

type ReportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (r *ReportRepository) Create(report *model.Report) error {
	return r.db.Create(report).Error
}

func (r *ReportRepository) GetByID(id uint) (*model.Report, error) {
	var report model.Report
	err := r.db.Preload("Task").Preload("Generator").Preload("FileMetadata").First(&report, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &report, err
}

func (r *ReportRepository) GetLatestByTaskID(taskID uint) (*model.Report, error) {
	var report model.Report
	err := r.db.Preload("Task").Preload("Generator").Preload("FileMetadata").Where("task_id = ?", taskID).Order("created_at desc").First(&report).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &report, err
}

func (r *ReportRepository) ListByTaskID(taskID uint) ([]model.Report, error) {
	var reports []model.Report
	err := r.db.Preload("Generator").Preload("FileMetadata").Where("task_id = ?", taskID).Order("created_at desc").Find(&reports).Error
	return reports, err
}

func (r *ReportRepository) Update(report *model.Report) error {
	return r.db.Save(report).Error
}

func (r *ReportRepository) Delete(id uint) error {
	return r.db.Delete(&model.Report{}, id).Error
}

func (r *ReportRepository) CountAll() (int64, error) {
	var count int64
	err := r.db.Model(&model.Report{}).Count(&count).Error
	return count, err
}
