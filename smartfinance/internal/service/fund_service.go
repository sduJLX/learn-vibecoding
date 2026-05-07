package service

import (
	"context"

	"github.com/JLX/smartfinance/internal/model"
	"github.com/JLX/smartfinance/internal/repository"
)

type FundService interface {
	GetByID(ctx context.Context, id uint64) (*model.Fund, error)
	List(ctx context.Context, page, pageSize int, filters map[string]string) (*model.PaginatedData, error)
	Search(ctx context.Context, keyword string, page, pageSize int) (*model.PaginatedData, error)
	GetNAVs(ctx context.Context, fundID uint64, limit int) ([]model.FundNav, error)
}

type fundService struct {
	fundRepo repository.FundRepository
}

func NewFundService(fundRepo repository.FundRepository) FundService {
	return &fundService{fundRepo: fundRepo}
}

func (s *fundService) GetByID(ctx context.Context, id uint64) (*model.Fund, error) {
	return s.fundRepo.FindByID(ctx, id)
}

func (s *fundService) List(ctx context.Context, page, pageSize int, filters map[string]string) (*model.PaginatedData, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	items, total, err := s.fundRepo.List(ctx, page, pageSize, filters)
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

func (s *fundService) Search(ctx context.Context, keyword string, page, pageSize int) (*model.PaginatedData, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	items, total, err := s.fundRepo.Search(ctx, keyword, page, pageSize)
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

func (s *fundService) GetNAVs(ctx context.Context, fundID uint64, limit int) ([]model.FundNav, error) {
	if limit < 1 || limit > 365 {
		limit = 30
	}
	return s.fundRepo.GetNAVs(ctx, fundID, limit)
}
