package service

import (

	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/repository"
)

type ChecklistService struct {
	repository      *repository.ChecklistRepository
}

func NewChecklistService(repository *repository.ChecklistRepository, auditLogService *AuditLogService) *ChecklistService {
	return &ChecklistService{
		repository:      repository,
	}
}

func (s *ChecklistService) List() ([]model.TaskChecklist, error) {
	return s.repository.List()
}