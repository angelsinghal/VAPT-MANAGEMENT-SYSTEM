package service

import (
	"errors"
	"time"

	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/repository"
	"github.com/angel/vapt-management-system/worker/notification"
)

type TaskService struct {
	repository          *repository.TaskRepository
	userRepository      *repository.UserRepository
	auditLogService     *AuditLogService
	notificationService *NotificationService
}

func NewTaskService(repository *repository.TaskRepository, userRepository *repository.UserRepository, auditLogService *AuditLogService, notificationService *NotificationService) *TaskService {
	return &TaskService{
		repository:          repository,
		userRepository:      userRepository,
		auditLogService:     auditLogService,
		notificationService: notificationService,
	}
}

func (s *TaskService) Create(creatorID uint, creatorName, ipAddress string, task *model.AuditTask) error {
	task.Status = "ASSIGNED"

	var auditor, reviewer *model.User;
	// Verify Auditor exists
	if task.AssignedAuditorID != nil {
		auditor, err := s.userRepository.GetByID(*task.AssignedAuditorID)
		if err != nil || auditor == nil {
			return errors.New("assigned auditor not found")
		}
		task.AssignedAuditorName=auditor.Name;
	}
	// Verify Reviewer exists
	if task.AssignedReviewerID != nil {
		reviewer, err := s.userRepository.GetByID(*task.AssignedReviewerID)
		if err != nil || reviewer == nil {
			return errors.New("assigned reviewer not found")
		}
		task.AssignedReviewerName=reviewer.Name;
	}

	if err := s.repository.Create(task); err != nil {
		return err
	}

	// Reload to get preloaded users
	dbTask, err := s.repository.GetByID(task.ID)
	if err == nil && dbTask != nil {
		*task = *dbTask
	}

	// Send Notifications to Auditor and Reviewer
	if task.AssignedAuditorID != nil && task.AssignedReviewerID != nil {
		dueDateStr := ""
		if task.DueDate != nil {
			dueDateStr = task.DueDate.Format("2006-01-02")
		}
		payload := notification.TaskAssignedPayload{
			Title:         task.Title,
			Description:   task.Description,
			Priority:      task.Priority,
			DueDate:       dueDateStr,
			AuditorName:   task.AssignedAuditorName,
			AuditorEmail:  auditor.Email,
			ReviewerName:  task.AssignedReviewerName,
			ReviewerEmail: reviewer.Email,
		}
		// Notify Auditor
		_ = s.notificationService.SendNotification(*task.AssignedAuditorID, notification.EventTaskAssigned, payload)
		// Notify Reviewer
		_ = s.notificationService.SendNotification(*task.AssignedReviewerID, notification.EventTaskAssigned, payload)
	}

	// Log Action
	_ = s.auditLogService.Log(&creatorID, creatorName, "Task Created", "tasks", task.ID, nil, task, ipAddress)
	return nil
}

func (s *TaskService) UpdateTask(performerID uint, performerName, ipAddress string, taskID uint, title, description, scope, priority string, dueDate *time.Time, auditorID, reviewerID *uint) (*model.AuditTask, error) {
	task, err := s.repository.GetByID(taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("task not found")
	}

	oldTask := *task

	if title != "" {
		task.Title = title
	}
	if description != "" {
		task.Description = description
	}
	if scope != "" {
		task.Scope = scope
	}
	if priority != "" {
		task.Priority = priority
	}
	if dueDate != nil {
		task.DueDate = dueDate
	}
	if auditorID != nil {
		auditor, err := s.userRepository.GetByID(*auditorID)
		if err != nil || auditor == nil {
			return nil, errors.New("auditor not found")
		}
		task.AssignedAuditorID = auditorID
	}
	if reviewerID != nil {
		reviewer, err := s.userRepository.GetByID(*reviewerID)
		if err != nil || reviewer == nil {
			return nil, errors.New("reviewer not found")
		}
		task.AssignedReviewerID = reviewerID
	}

	if err := s.repository.Update(task); err != nil {
		return nil, err
	}

	// Reload preloads
	dbTask, _ := s.repository.GetByID(task.ID)
	if dbTask != nil {
		task = dbTask
	}

	_ = s.auditLogService.Log(&performerID, performerName, "Task Updated", "tasks", task.ID, oldTask, task, ipAddress)
	return task, nil
}

func (s *TaskService) List(status, priority string, auditorID, reviewerID *uint, startDateStr, endDateStr string, page, limit int, sortBy, order string) ([]model.AuditTask, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	var startDate, endDate *time.Time
	if startDateStr != "" {
		if t, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = &t
		}
	}
	if endDateStr != "" {
		if t, err := time.Parse("2006-01-02", endDateStr); err == nil {
			// Include the whole day
			t = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endDate = &t
		}
	}

	return s.repository.List(status, priority, auditorID, reviewerID, startDate, endDate, limit, offset, sortBy, order)
}

func (s *TaskService) GetByID(taskID uint) (*model.AuditTask, error) {
	return s.repository.GetByID(taskID)
}

