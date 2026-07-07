package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/angel/vapt-management-system/config"
	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/repository"
	jwtpkg "github.com/angel/vapt-management-system/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	cfg             *config.Config
	userRepository  *repository.UserRepository
	jwtManager      *jwtpkg.Manager
	auditLogService *AuditLogService
}

func NewAuthService(cfg *config.Config, userRepository *repository.UserRepository, jwtManager *jwtpkg.Manager, auditLogService *AuditLogService) *AuthService {
	return &AuthService{
		cfg:             cfg,
		userRepository:  userRepository,
		jwtManager:      jwtManager,
		auditLogService: auditLogService,
	}
}

func (s *AuthService) Login(email, password, ipAddress string) (string, *model.User, error) {
	user, err := s.userRepository.GetByEmail(email)
	if err != nil {
		return "", nil, err
	}
	if user == nil {
		return "", nil, errors.New("invalid credentials")
	}

	if user.Status != "ACTIVE" {
		return "", nil, errors.New("your account has been deactivated")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	// Fetch role name
	roleName := user.Role
	
	// Generate Access Token
	accessTTL := time.Duration(s.cfg.JWT.AccessTokenTTL) * time.Minute
	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, roleName, accessTTL)
	if err != nil {
		return "", nil, fmt.Errorf("generate access token: %w", err)
	}
	
	_ = s.auditLogService.Log(&user.ID, user.Name, "User Logged In", "users", user.ID, nil, nil, ipAddress)

	return accessToken, user, nil
}

func (s *AuthService) ChangePassword(userID uint, oldPassword, newPassword, ipAddress string) error {
	user, err := s.userRepository.GetByID(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	// Compare old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return errors.New("incorrect old password")
	}

	// Hash new password
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hash)
	if err := s.userRepository.Update(user); err != nil {
		return err
	}

	_ = s.auditLogService.Log(&user.ID, user.Name, "Password Changed", "users", userID, nil, nil, ipAddress)

	return nil
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}
