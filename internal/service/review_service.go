package service

import (
	"errors"
	"time"

	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/repository"
	"github.com/angel/vapt-management-system/worker/notification"
)

type ReviewService struct {
	reviewRepo          *repository.ReviewRepository
	taskRepo            *repository.TaskRepository
	notificationService *NotificationService
	auditLogService     *AuditLogService
	userRepo             *repository.UserRepository
}

func NewReviewService(
	reviewRepo *repository.ReviewRepository,
	reportRepo *repository.ReportRepository,
	taskRepo *repository.TaskRepository,
	notificationService *NotificationService,
	auditLogService *AuditLogService,
	userRepo *repository.UserRepository,
) *ReviewService {
	return &ReviewService{
		reviewRepo:          reviewRepo,
		taskRepo:            taskRepo,
		notificationService: notificationService,
		auditLogService:     auditLogService,
		userRepo :  		 userRepo,
	}
}

func (s *ReviewService) CreateReview(reviewerID uint, reviewerName, ipAddress string, taskID uint, comments string) (*model.Review, error) {
	if comments == "" {
		return nil, errors.New("comments are required when requesting changes")
	}

	task, err := s.taskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("task not found")
	}

	// 1. Create Review history record
	review := &model.Review{
		ReviewerID: reviewerID,
		Comments:   comments,
		CreatedAt:  time.Now(),
	}

	if err := s.reviewRepo.Create(review); err != nil {
		return nil, err
	}

	auditor, err:= s.userRepo.GetByID(*task.AssignedAuditorID)
	if err != nil {
		return nil, err
	}
	auditorEmail := auditor.Email
	// 3. Log Action
	_ = s.auditLogService.Log(&reviewerID, reviewerName, "Changes Requested", "reviews", review.ID, nil, *review, ipAddress)

	// 4. Send asynchronous email to Auditor
	if task.AssignedAuditorID != nil {
		_ = s.notificationService.SendNotification(*task.AssignedAuditorID, notification.EventChangesRequested, notification.RequestChangesPayload{
			TaskID:       task.ID,
			TaskTitle:    task.Title,
			AuditorName:  task.AssignedAuditorName,
			AuditorEmail: auditorEmail,
			Comments:     comments,
		})
	}

	return review, nil
}

func (s *ReviewService) GetReviewHistory(taskID uint) ([]model.Review, error) {
	return s.reviewRepo.ListByTaskID(taskID)
}

// UpdateReview modifies the comment of an existing review.
func (s *ReviewService) UpdateReview(reviewID uint, comments string) (*model.Review, error) {
    rev, err := s.reviewRepo.GetByID(reviewID)
    if err != nil {
        return nil, err
    }
    if rev == nil {
        return nil, errors.New("review not found")
    }
    rev.Comments = comments
    rev.UpdatedAt = time.Now()
    if err := s.reviewRepo.Update(rev); err != nil {
        return nil, err
    }
    return rev, nil
}

