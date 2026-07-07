package repository

import (
	"errors"
	"fmt"
	"time"

	"github.com/angel/vapt-management-system/internal/model"
	"gorm.io/gorm"
)

type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(task *model.AuditTask) error {
	return r.db.Create(task).Error
}

func (r *TaskRepository) GetByID(id uint) (*model.AuditTask, error) {
	var task model.AuditTask
	err := r.db.Preload("AssignedAuditor").Preload("AssignedReviewer").Preload("Creator").First(&task, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &task, err
}

func (r *TaskRepository) List(status, priority string, auditorID, reviewerID *uint, startDate, endDate *time.Time, limit, offset int, sortBy, order string) ([]model.AuditTask, int64, error) {
	var tasks []model.AuditTask
	var total int64

	query := r.db.Model(&model.AuditTask{}).Preload("AssignedAuditor").Preload("AssignedReviewer").Preload("Creator")

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if priority != "" {
		query = query.Where("priority = ?", priority)
	}
	if auditorID != nil && *auditorID > 0 {
		query = query.Where("assigned_auditor_id = ?", *auditorID)
	}
	if reviewerID != nil && *reviewerID > 0 {
		query = query.Where("assigned_reviewer_id = ?", *reviewerID)
	}
	if startDate != nil {
		query = query.Where("created_at >= ?", *startDate)
	}
	if endDate != nil {
		query = query.Where("created_at <= ?", *endDate)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if sortBy == "" {
		sortBy = "created_at"
	} else {
		switch sortBy {
		case "title":
			sortBy = "title"
		case "status":
			sortBy = "status"
		case "priority":
			sortBy = "priority"
		case "due_date":
			sortBy = "due_date"
		default:
			sortBy = "created_at"
		}
	}

	if order != "asc" && order != "desc" {
		order = "desc"
	}

	query = query.Order(sortBy + " " + order)

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset >= 0 {
		query = query.Offset(offset)
	}

	err := query.Find(&tasks).Error
	return tasks, total, err
}

func (r *TaskRepository) Update(task *model.AuditTask) error {
	return r.db.Save(task).Error
}

func (r *TaskRepository) CountAll() (int64, error) {
	var count int64
	err := r.db.Model(&model.AuditTask{}).Count(&count).Error
	return count, err
}

func (r *TaskRepository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.Model(&model.AuditTask{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

func validateStatusTransition(current, next string) error {
	if current == next {
		return nil
	}

	validTransitions := map[string][]string{
		"ASSIGNED":          {"IN_PROGRESS"},
		"IN_PROGRESS":       {"UNDER_REVIEW"},
		"UNDER_REVIEW":      {"CHANGES_REQUESTED", "REVIEWED", "COMPLETED"},
		"CHANGES_REQUESTED": {"UNDER_REVIEW"},
		"REVIEWED":          {"COMPLETED"},
		"COMPLETED":         {},
	}

	allowed, ok := validTransitions[current]
	if !ok {
		return fmt.Errorf("invalid current status: %s", current)
	}

	for _, a := range allowed {
		if a == next {
			return nil
		}
	}

	return fmt.Errorf("invalid status transition: %s -> %s", current, next)
}