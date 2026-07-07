package service

import (
	"encoding/json"
	"time"

	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/repository"
)

type AuditLogService struct {
	repository *repository.AuditLogRepository
}

func NewAuditLogService(repository *repository.AuditLogRepository) *AuditLogService {
	return &AuditLogService{repository: repository}
}

func (s *AuditLogService) Log(userID *uint, userName, actionType, entityType string, entityID uint, oldValue, newValue any, ipAddress string) error {
	var oldJSON, newJSON string

	if oldValue != nil {
		if bytes, err := json.Marshal(oldValue); err == nil {
			oldJSON = string(bytes)
		}
	}
	if newValue != nil {
		if bytes, err := json.Marshal(newValue); err == nil {
			newJSON = string(bytes)
		}
	}

	log := &model.ActionLog{
		UserID:     userID,
		UserName:   userName,
		ActionType: actionType,
		EntityType: entityType,
		EntityID:   entityID,
		OldValue:   oldJSON,
		NewValue:   newJSON,
		Timestamp:  time.Now(),
		IPAddress:  ipAddress,
	}
	return s.repository.Create(log)
}

func (s *AuditLogService) List(userID *uint, actionType string, startDate, endDate *time.Time, page, limit int, sortBy, order string) ([]model.ActionLog, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit
	return s.repository.List(userID, actionType, startDate, endDate, limit, offset, sortBy, order)
}
