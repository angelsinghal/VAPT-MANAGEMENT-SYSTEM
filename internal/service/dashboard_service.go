package service

import (
	"github.com/angel/vapt-management-system/internal/repository"
) 

type DashboardService struct {
	userRepo *repository.UserRepository
	taskRepo *repository.TaskRepository
}

func NewDashboardService(userRepo *repository.UserRepository, taskRepo *repository.TaskRepository) *DashboardService {
	return &DashboardService{userRepo: userRepo, taskRepo: taskRepo}
}

func (s *DashboardService) GetAdminDashboard() (map[string]any, error) {
	users, _, err := s.userRepo.List("", "", 10000, 0, "", "")
	if err != nil {
		return nil, err
	}
	tasks, _, err := s.taskRepo.List("", "", nil, nil, nil, nil, 10000, 0, "", "")
	if err != nil {
		return nil, err
	}
	var auditors, reviewers int
	for _, user := range users {
		if user.Role != "" {
			switch user.Role {
			case "AUDITOR":
				auditors++
			case "REVIEWER":
				reviewers++
			case "AUDITOR_AND_REVIEWER":
				auditors++
				reviewers++
			}
		}
	}
	pendingReviews := 0
	completedAudits := 0
	for _, task := range tasks {
		if task.Status == "SUBMITTED_FOR_REVIEW" || task.Status == "CHANGES_REQUESTED" {
			pendingReviews++
		}
		if task.Status == "COMPLETED" || task.Status == "APPROVED" {
			completedAudits++
		}
	}
	return map[string]any{
		"total_users": len(users),
		"total_auditors": auditors,
		"total_reviewers": reviewers,
		"total_tasks": len(tasks),
		"pending_reviews": pendingReviews,
		"completed_audits": completedAudits,
	}, nil
}