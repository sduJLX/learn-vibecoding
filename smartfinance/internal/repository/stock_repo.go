package repository

import (
	"context"

	"github.com/JLX/smartfinance/internal/model"
	"gorm.io/gorm"
)

type StockRepository interface {
	Create(ctx context.Context, stock *model.Stock) error
	FindByID(ctx context.Context, id uint64) (*model.Stock, error)
	FindByCode(ctx context.Context, code string) (*model.Stock, error)
	List(ctx context.Context, page, pageSize int, filters map[string]string) ([]model.Stock, int64, error)
	Search(ctx context.Context, keyword string, page, pageSize int) ([]model.Stock, int64, error)
	GetPrices(ctx context.Context, stockID uint64, limit int) ([]model.StockPrice, error)
	CreatePrice(ctx context.Context, price *model.StockPrice) error
}

type stockRepo struct {
	db *gorm.DB
}

func NewStockRepo(db *gorm.DB) StockRepository {
	return &stockRepo{db: db}
}

func (r *stockRepo) Create(ctx context.Context, stock *model.Stock) error {
	return r.db.WithContext(ctx).Create(stock).Error
}

func (r *stockRepo) FindByID(ctx context.Context, id uint64) (*model.Stock, error) {
	var s model.Stock
	err := r.db.WithContext(ctx).First(&s, id).Error
	return &s, err
}

func (r *stockRepo) FindByCode(ctx context.Context, code string) (*model.Stock, error) {
	var s model.Stock
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&s).Error
	return &s, err
}

func (r *stockRepo) List(ctx context.Context, page, pageSize int, filters map[string]string) ([]model.Stock, int64, error) {
	var stocks []model.Stock
	var total int64
	query := r.db.WithContext(ctx).Model(&model.Stock{}).Where("status = 1")
	if s, ok := filters["sector"]; ok && s != "" {
		query = query.Where("sector = ?", s)
	}
	query.Count(&total)
	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("id ASC").Find(&stocks).Error
	return stocks, total, err
}

func (r *stockRepo) Search(ctx context.Context, keyword string, page, pageSize int) ([]model.Stock, int64, error) {
	var stocks []model.Stock
	var total int64
	like := "%" + keyword + "%"
	query := r.db.WithContext(ctx).Model(&model.Stock{}).
		Where("(code LIKE ? OR name LIKE ?) AND status = 1", like, like)
	query.Count(&total)
	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("id ASC").Find(&stocks).Error
	return stocks, total, err
}

func (r *stockRepo) GetPrices(ctx context.Context, stockID uint64, limit int) ([]model.StockPrice, error) {
	var prices []model.StockPrice
	err := r.db.WithContext(ctx).
		Where("stock_id = ?", stockID).
		Order("date DESC").
		Limit(limit).
		Find(&prices).Error
	return prices, err
}

func (r *stockRepo) CreatePrice(ctx context.Context, price *model.StockPrice) error {
	return r.db.WithContext(ctx).Create(price).Error
}
