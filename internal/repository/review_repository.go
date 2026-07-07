package repository

import (
	"errors"

	"github.com/angel/vapt-management-system/internal/model"
	"gorm.io/gorm"
)

type ReviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) Create(review *model.Review) error {
	return r.db.Create(review).Error
}

func (r *ReviewRepository) GetByID(id uint) (*model.Review, error) {
	var review model.Review
	err := r.db.First(&review, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &review, err
}

func (r *ReviewRepository) ListByTaskID(taskID uint) ([]model.Review, error) {
	var reviews []model.Review
	err := r.db.Where("task_id = ?", taskID).Order("reviews.created_at desc").Find(&reviews).Error
	return reviews, err
}

func (r *ReviewRepository) Update(review *model.Review) error {
	return r.db.Save(review).Error
}
