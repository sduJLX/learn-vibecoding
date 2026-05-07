package repository

import (
	"context"

	"github.com/JLX/smartfinance/internal/model"
	"gorm.io/gorm"
)

type PortfolioRepository interface {
	Create(ctx context.Context, p *model.Portfolio) error
	FindByID(ctx context.Context, id uint64) (*model.Portfolio, error)
	ListByUser(ctx context.Context, userID uint64) ([]model.Portfolio, error)
	Update(ctx context.Context, p *model.Portfolio) error
	Delete(ctx context.Context, id, userID uint64) error
	CreateTrade(ctx context.Context, t *model.TradeRecord) error
	ListTrades(ctx context.Context, portfolioID uint64) ([]model.TradeRecord, error)
}

type portfolioRepo struct {
	db *gorm.DB
}

func NewPortfolioRepo(db *gorm.DB) PortfolioRepository {
	return &portfolioRepo{db: db}
}

func (r *portfolioRepo) Create(ctx context.Context, p *model.Portfolio) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *portfolioRepo) FindByID(ctx context.Context, id uint64) (*model.Portfolio, error) {
	var p model.Portfolio
	err := r.db.WithContext(ctx).First(&p, id).Error
	return &p, err
}

func (r *portfolioRepo) ListByUser(ctx context.Context, userID uint64) ([]model.Portfolio, error) {
	var portfolios []model.Portfolio
	err := r.db.WithContext(ctx).Where("user_id = ? AND status = 1", userID).Order("created_at DESC").Find(&portfolios).Error
	return portfolios, err
}

func (r *portfolioRepo) Update(ctx context.Context, p *model.Portfolio) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *portfolioRepo) Delete(ctx context.Context, id, userID uint64) error {
	return r.db.WithContext(ctx).
		Model(&model.Portfolio{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("status", 0).Error
}

func (r *portfolioRepo) CreateTrade(ctx context.Context, t *model.TradeRecord) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *portfolioRepo) ListTrades(ctx context.Context, portfolioID uint64) ([]model.TradeRecord, error) {
	var trades []model.TradeRecord
	err := r.db.WithContext(ctx).
		Where("portfolio_id = ?", portfolioID).
		Order("trade_date DESC").
		Find(&trades).Error
	return trades, err
}
