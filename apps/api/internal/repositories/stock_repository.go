package repositories

import (
	"apps/api/internal/models"
	"context"
	"database/sql"
)

type Repository interface {
	Create(ctx context.Context, stock models.Stock) (*models.Stock, error)
	GetAll(ctx context.Context) ([]models.Stock, error)
}

type stockRespository struct {
	db *sql.DB
}

func NewStockRespository(db *sql.DB) Repository {
	return &stockRespository{db: db}
}

func (r *stockRespository) Create(ctx context.Context, stock models.Stock) (*models.Stock, error) {
	query := `
		INSERT INTO stocks (ticker, target_from, target_to, company, action, brokerage, rating_from, rating_to, time)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, ticker, target_from, target_to, company, action, brokerage, rating_from, rating_to, time
	`

	var createdStock models.Stock
	err := r.db.QueryRowContext(ctx, query, stock.Ticker, stock.TargetFrom, stock.TargetTo, stock.Company, stock.Action, stock.Brokerage, stock.RatingFrom, stock.RatingTo, stock.Time).Scan(&createdStock.ID, &createdStock.Ticker, &createdStock.TargetFrom, &createdStock.TargetTo, &createdStock.Company, &createdStock.Action, &createdStock.Brokerage, &createdStock.RatingFrom, &createdStock.RatingTo, &createdStock.Time)
	if err != nil {
		return nil, err
	}
	return &createdStock, nil
}

func (r *stockRespository) GetAll(ctx context.Context) ([]models.Stock, error) {
	query := `
		SELECT id, ticker, target_from, target_to, company, action, brokerage, rating_from, rating_to, time
		FROM stocks
	`

	var stocks []models.Stock
	_, err := r.db.QueryContext(ctx, query, &stocks)
	if err != nil {
		return nil, err
	}
	return stocks, nil
}
