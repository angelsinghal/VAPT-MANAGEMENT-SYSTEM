package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/repository"
	"github.com/angel/vapt-management-system/worker/notification"
	"github.com/redis/go-redis/v9"
)

type NotificationService struct {
	notificationRepo *repository.NotificationRepository
	rdb              *redis.Client
}

func NewNotificationService(notificationRepo *repository.NotificationRepository, rdb *redis.Client) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		rdb:              rdb,
	}
}

func (s *NotificationService) SendNotification(userID uint, eventType notification.NotificationType, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	// 1. Record in DB notifications table
	notif := &model.Notification{
		UserID:     userID,
		Event:      string(eventType),
		Payload:    string(body),
		Status:     "QUEUED",
		RetryCount: 0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := s.notificationRepo.Create(notif); err != nil {
		return err
	}

	// 2. Publish to Redis Queue
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := notification.Publish(ctx, s.rdb, eventType, payload); err != nil {
		// Update DB status to fail if Redis enqueuing fails
		_ = s.notificationRepo.MarkFailed(notif.ID)
		return err
	}

	return nil
}
