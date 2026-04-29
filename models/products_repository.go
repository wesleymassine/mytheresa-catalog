package models

import (
	"context"
	"errors"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("record not found")

// ErrConflict is returned when a record violates a unique constraint.
var ErrConflict = errors.New("record already exists")

// ProductFilter holds the parameters for querying products.
type ProductFilter struct {
	Category string
	MaxPrice *decimal.Decimal
	Offset   int
	Limit    int
}

// ProductsRepository handles product persistence.
type ProductsRepository struct {
	db *gorm.DB
}

// NewProductsRepository creates a new ProductsRepository.
func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{db: db}
}

// GetProducts returns a paginated and filtered list of products along with the total count.
func (r *ProductsRepository) GetProducts(ctx context.Context, filter ProductFilter) ([]Product, int64, error) {
	var products []Product
	var total int64

	q := r.db.WithContext(ctx).Model(&Product{})

	if filter.Category != "" {
		q = q.Where("category_id = (?)",
			r.db.Model(&Category{}).Select("id").Where("code = ?", filter.Category),
		)
	}

	if filter.MaxPrice != nil {
		q = q.Where("price < ?", filter.MaxPrice)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := q.Preload("Category").Preload("Variants").
		Offset(filter.Offset).Limit(filter.Limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// GetProductByCode returns a single product with its variants and category.
func (r *ProductsRepository) GetProductByCode(ctx context.Context, code string) (*Product, error) {
	var product Product
	
	err := r.db.WithContext(ctx).
		Preload("Category").
		Preload("Variants").
		Where("code = ?", code).
		First(&product).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}

	return &product, err
}
