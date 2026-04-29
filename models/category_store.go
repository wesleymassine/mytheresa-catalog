package models

import (
	"context"

	"gorm.io/gorm"
)

// CategoriesRepository handles category persistence.
type CategoriesRepository struct {
	db *gorm.DB
}

// NewCategoriesRepository creates a new categories repository.
func NewCategoriesRepository(db *gorm.DB) *CategoriesRepository {
	return &CategoriesRepository{db: db}
}

// GetAll returns all categories.
func (r *CategoriesRepository) GetAll(ctx context.Context) ([]Category, error) {
	var categories []Category

	if err := r.db.WithContext(ctx).Find(&categories).Error; err != nil {
		return nil, err
	}

	return categories, nil
}

// Create persists a new category and returns it with the generated ID.
func (r *CategoriesRepository) Create(ctx context.Context, category Category) (Category, error) {
	if err := r.db.WithContext(ctx).Create(&category).Error; err != nil {
		return Category{}, err
	}
	
	return category, nil
}
