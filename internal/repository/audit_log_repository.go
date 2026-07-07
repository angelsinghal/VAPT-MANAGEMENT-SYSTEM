package repository

import (
	"time"

	"github.com/angel/vapt-management-system/internal/model"
	"gorm.io/gorm"
)

type AuditLogRepository struct {
	db *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(log *model.ActionLog) error {
	return r.db.Create(log).Error
}

func (r *AuditLogRepository) List(userID *uint, actionType string, startDate, endDate *time.Time, limit, offset int, sortBy, order string) ([]model.ActionLog, int64, error) {
	var logs []model.ActionLog
	var total int64

	query := r.db.Model(&model.ActionLog{}).Preload("User")

	if userID != nil && *userID > 0 {
		query = query.Where("user_id = ?", *userID)
	}
	if actionType != "" {
		query = query.Where("action_type = ?", actionType)
	}
	if startDate != nil {
		query = query.Where("timestamp >= ?", *startDate)
	}
	if endDate != nil {
		query = query.Where("timestamp <= ?", *endDate)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if sortBy == "" {
		sortBy = "timestamp"
	} else {
		switch sortBy {
		case "timestamp":
			sortBy = "timestamp"
		case "action_type":
			sortBy = "action_type"
		case "entity_type":
			sortBy = "entity_type"
		default:
			sortBy = "timestamp"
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

	err := query.Find(&logs).Error
	return logs, total, err
}
