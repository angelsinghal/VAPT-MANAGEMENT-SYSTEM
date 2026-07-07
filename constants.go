package internal

type UserRole string

const (
	RoleAuditor UserRole = "AUDITOR"
	RoleReviewer  UserRole = "REVIEWER"
	RoleAuditorAndReviewer UserRole = "AUDITOR_AND_REVIEWER"
)

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "AUDIT_IN_PROGRESS"
	TaskStatusInProgress TaskStatus = "REVIEW_IN_PROGRESS"
	TaskStatusCompleted  TaskStatus = "COMPLETED"
)