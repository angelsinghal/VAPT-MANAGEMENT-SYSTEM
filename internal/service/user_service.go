package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"

	"github.com/angel/vapt-management-system/config"
	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/repository"
	"github.com/angel/vapt-management-system/worker/notification"
)

type UserService struct {
	cfg                 *config.Config
	repository          *repository.UserRepository
	roleRepository      *repository.ReviewRepository // Wait, we need role repo or gorm directly. Let's query db or use role repo.
	notificationService *NotificationService
	auditLogService     *AuditLogService
}

func NewUserService(cfg *config.Config, repository *repository.UserRepository, notificationService *NotificationService, auditLogService *AuditLogService) *UserService {
	return &UserService{
		cfg:                 cfg,
		repository:          repository,
		notificationService: notificationService,
		auditLogService:     auditLogService,
	}
}

// GenerateRandomPassword creates a cryptographically secure random password
func GenerateRandomPassword(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()"
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	for i, b := range bytes {
		bytes[i] = charset[b%byte(len(charset))]
	}
	return string(bytes), nil
}

func (s *UserService) Create(performerID *uint, performerName, ipAddress string, user *model.User) (string, error) {
	// Check email uniqueness
	existing, err := s.repository.GetByEmail(user.Email)
	if err != nil {
		return "", err
	}
	if existing != nil {
		return "", errors.New("email already exists")
	}

	// 1. Generate secure random password
	tempPassword, err := GenerateRandomPassword(12)
	if err != nil {
		return "", fmt.Errorf("generate random password: %w", err)
	}

	// 2. Hash using bcrypt
	hash, err := bcrypt.GenerateFromPassword([]byte(tempPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	user.PasswordHash = string(hash)
	user.Status = "ACTIVE"

	// 3. Save to database
	if err := s.repository.Create(user); err != nil {
		return "", err
	}

	// Load preloaded Role relation for email and logs
	createdUser, err := s.repository.GetByID(user.ID)
	if err == nil && createdUser != nil {
		*user = *createdUser
	}

	// 4. Send asynchronous email credentials
	loginURL := fmt.Sprintf("%s/login", s.cfg.App.BaseURL)
	emailPayload := notification.UserCreatedPayload{
		Name:     user.Name,
		Email:    user.Email,
		Password: user.PasswordHash,
		LoginURL: loginURL,
	}
	_ = s.notificationService.SendNotification(user.ID, notification.EventUserCreated, emailPayload)

	// 5. Log action
	_ = s.auditLogService.Log(performerID, performerName, "User Created", "users", user.ID, nil, user, ipAddress)

	return tempPassword, nil
}

func (s *UserService) Update(performerID *uint, performerName, ipAddress string, userID uint, name, role, status string) (*model.User, error) {
	user, err := s.repository.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	oldUser := *user

	if name != "" {
		user.Name = name
	}
	if status != "" {
		if status != "ACTIVE" && status != "INACTIVE" {
			return nil, errors.New("invalid status: must be ACTIVE or INACTIVE")
		}
		user.Status = status
	}
	if role != "" {
		user.Role = role
	}

	if err := s.repository.Update(user); err != nil {
		return nil, err
	}

	// Preload role
	updatedUser, _ := s.repository.GetByID(userID)
	if updatedUser != nil {
		user = updatedUser
	}

	_ = s.auditLogService.Log(performerID, performerName, "User Updated", "users", userID, oldUser, user, ipAddress)

	return user, nil
}

func (s *UserService) Delete(performerID *uint, performerName, ipAddress string, id uint) error {
	user, err := s.repository.GetByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	if err := s.repository.Delete(id); err != nil {
		return err
	}

	_ = s.auditLogService.Log(performerID, performerName, "User Deleted", "users", id, user, nil, ipAddress)
	return nil
}

func (s *UserService) ResetPassword(performerID *uint, performerName, ipAddress string, id uint) (string, error) {
	user, err := s.repository.GetByID(id)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", errors.New("user not found")
	}

	oldUser := *user

	tempPassword, err := GenerateRandomPassword(12)
	if err != nil {
		return "", err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(tempPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	user.PasswordHash = string(hash)
	if err := s.repository.Update(user); err != nil {
		return "", err
	}

	// Asynchronously notify
	loginURL := fmt.Sprintf("%s/login", s.cfg.App.BaseURL)
	emailPayload := notification.PasswordResetPayload{
		Name:     user.Name,
		Email:    user.Email,
		Password: tempPassword,
		LoginURL: loginURL,
	}
	_ = s.notificationService.SendNotification(user.ID, notification.EventPasswordReset, emailPayload)

	_ = s.auditLogService.Log(performerID, performerName, "Password Reset", "users", id, oldUser, user, ipAddress)

	return tempPassword, nil
}

func (s *UserService) List(roleName, status string, page, limit int, sortBy, order string) ([]model.User, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit
	return s.repository.List(roleName, status, limit, offset, sortBy, order)
}

func (s *UserService) GetByID(id uint) (*model.User, error) {
	return s.repository.GetByID(id)
}
