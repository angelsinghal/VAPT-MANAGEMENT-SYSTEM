package repository

import (
	"errors"
	"time"

	"github.com/angel/vapt-management-system/internal/model"
	"gorm.io/gorm"
)

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(notif *model.Notification) error {
	return r.db.Create(notif).Error
}

func (r *NotificationRepository) GetByID(id uint) (*model.Notification, error) {
	var notif model.Notification
	err := r.db.First(&notif, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &notif, err
}

func (r *NotificationRepository) ListPending() ([]model.Notification, error) {
	var list []model.Notification
	err := r.db.Where("status = ?", "QUEUED").Find(&list).Error
	return list, err
}

func (r *NotificationRepository) MarkProcessing(id uint) error {
	return r.db.Model(&model.Notification{}).Where("id = ?", id).Updates(map[string]any{
		"status":     "PROCESSING",
		"updated_at": time.Now(),
	}).Error
}

func (r *NotificationRepository) MarkSent(id uint) error {
	return r.db.Model(&model.Notification{}).Where("id = ?", id).Updates(map[string]any{
		"status":     "SENT",
		"updated_at": time.Now(),
	}).Error
}

func (r *NotificationRepository) MarkFailed(id uint) error {
	return r.db.Model(&model.Notification{}).Where("id = ?", id).Updates(map[string]any{
		"status":     "FAILED",
		"updated_at": time.Now(),
	}).Error
}

func (r *NotificationRepository) IncrementRetry(id uint) error {
	return r.db.Model(&model.Notification{}).Where("id = ?", id).Updates(map[string]any{
		"retry_count": gorm.Expr("retry_count + 1"),
		"status":      "QUEUED",
		"updated_at":  time.Now(),
	}).Error
}
