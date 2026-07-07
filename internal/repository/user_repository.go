package repository

import (
	"errors"

	"github.com/angel/vapt-management-system/internal/model"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) GetByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Preload("Role").Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *UserRepository) GetByID(id uint) (*model.User, error) {
	var user model.User
	err := r.db.Preload("Role").First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *UserRepository) List(roleName, status string, limit, offset int, sortBy, order string) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	query := r.db.Model(&model.User{}).Preload("Role")

	if roleName != "" {
		query = query.Where("users.role = ?", roleName)
	}
	if status != "" {
		query = query.Where("users.status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if sortBy == "" {
		sortBy = "users.created_at"
	} else {
		// Prevent SQL injection by normalizing field names
		switch sortBy {
		case "name":
			sortBy = "users.name"
		case "email":
			sortBy = "users.email"
		case "status":
			sortBy = "users.status"
		default:
			sortBy = "users.created_at"
		}
	}

	if order != "asc" && order != "desc" {
		order = "desc"
	}

	query = query.Order(sortBy + " " + order)

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset >= 0 {
		query = query.Offset(offset)
	}

	err := query.Find(&users).Error
	return users, total, err
}

func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&model.User{}, id).Error
}

func (r *UserRepository) CountAuditors() (int64, error) {
	var count int64
	err := r.db.Model(&model.User{}).Joins("JOIN roles ON roles.id = users.role_id").Where("roles.name = 'AUDITOR' AND users.status = 'ACTIVE'").Count(&count).Error
	return count, err
}

func (r *UserRepository) CountReviewers() (int64, error) {
	var count int64
	err := r.db.Model(&model.User{}).Joins("JOIN roles ON roles.id = users.role_id").Where("roles.name = 'REVIEWER' AND users.status = 'ACTIVE'").Count(&count).Error
	return count, err
}
