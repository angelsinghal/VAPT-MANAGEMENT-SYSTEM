package dto

type NotificationRequest struct {
	TaskId uint   `json:"task_id" binding:"required"`
	FromUser  uint `json:"from" binding:"required"`
	ToUser  uint `json:"to" binding:"required"`
	NotificationType string `json:"notification_type" binding:"required"`
}

type NotificationResponse struct {
	ID          uint   `json:"id"`
	TaskId      uint   `json:"task_id"`
}