package repositories

import (
	"apps/api/internal/models"
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, stock models.Stock) (*models.Stock, error)
	CreateBatch(ctx context.Context, stocks []models.Stock) error
	GetAll(ctx context.Context) ([]models.Stock, error)
}

type stockRespository struct {
	db *gorm.DB
}

func NewStockRespository(db *gorm.DB) Repository {
	return &stockRespository{db: db}
}

func (r *stockRespository) Create(ctx context.Context, stock models.Stock) (*models.Stock, error) {
	err := r.db.WithContext(ctx).Create(&stock).Error
	if err != nil {
		return nil, err
	}
	return &stock, nil
}

func (r *stockRespository) CreateBatch(ctx context.Context, stocks []models.Stock) error {
	if len(stocks) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(stocks, 100).Error
}

func (r *stockRespository) GetAll(ctx context.Context) ([]models.Stock, error) {
	var stocks []models.Stock
	err := r.db.WithContext(ctx).Find(&stocks).Error
	if err != nil {
		return nil, err
	}
	return stocks, nil
}
