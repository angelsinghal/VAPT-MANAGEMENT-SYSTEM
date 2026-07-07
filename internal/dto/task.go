package dto

type CreateTaskRequest struct {
	Title             string `json:"title" binding:"required"`
	Description       string `json:"description"`
	TargetApplication string `json:"target_application" binding:"required"`
	Status            string `json:"status"`
	DueDate           string `json:"due_date"`
	AuditorID uint `json:"auditor_id" binding:"required"`
	ReviewerID uint `json:"reviewer_id" binding:"required"`
}

type UpdateTaskStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type AssignAuditorRequest struct {
	AuditorID uint `json:"auditor_id" binding:"required"`
}

type AssignReviewerRequest struct {
	ReviewerID uint `json:"reviewer_id" binding:"required"`
}
