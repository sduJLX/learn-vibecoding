package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/JLX/smartfinance/internal/model"
	"github.com/JLX/smartfinance/internal/repository"
)

type StockService interface {
	GetByID(ctx context.Context, id uint64) (*model.Stock, error)
	List(ctx context.Context, page, pageSize int, filters map[string]string) (*model.PaginatedData, error)
	Search(ctx context.Context, keyword string, page, pageSize int) (*model.PaginatedData, error)
	GetPrices(ctx context.Context, stockID uint64, limit int) ([]model.StockPrice, error)
}

type stockService struct {
	stockRepo   repository.StockRepository
	cacheSvc    CacheService
}

func NewStockService(stockRepo repository.StockRepository, cacheSvc CacheService) StockService {
	return &stockService{stockRepo: stockRepo, cacheSvc: cacheSvc}
}

func (s *stockService) GetByID(ctx context.Context, id uint64) (*model.Stock, error) {
	cacheKey := fmt.Sprintf("stock:detail:%d", id)
	jsonStr, err := s.cacheSvc.GetOrSet(ctx, cacheKey, 5*time.Minute, func() (interface{}, error) {
		return s.stockRepo.FindByID(ctx, id)
	})
	if err != nil {
		return nil, err
	}
	var stock model.Stock
	if err := json.Unmarshal([]byte(jsonStr), &stock); err != nil {
		return nil, err
	}
	return &stock, nil
}
func (s *stockService) List(ctx context.Context, page, pageSize int, filters map[string]string) (*model.PaginatedData, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	items, total, err := s.stockRepo.List(ctx, page, pageSize, filters)
	if err != nil {
		return nil, err
	}
	totalPages := (total + int64(pageSize) - 1) / int64(pageSize)
	return &model.PaginatedData{
		Items: items,
		Pagination: model.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *stockService) Search(ctx context.Context, keyword string, page, pageSize int) (*model.PaginatedData, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	items, total, err := s.stockRepo.Search(ctx, keyword, page, pageSize)
	if err != nil {
		return nil, err
	}
	totalPages := (total + int64(pageSize) - 1) / int64(pageSize)
	return &model.PaginatedData{
		Items: items,
		Pagination: model.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *stockService) GetPrices(ctx context.Context, stockID uint64, limit int) ([]model.StockPrice, error) {
	if limit < 1 || limit > 365 {
		limit = 30
	}
	return s.stockRepo.GetPrices(ctx, stockID, limit)
}
