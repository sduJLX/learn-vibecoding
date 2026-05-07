package service

import (
	"context"
	"fmt"

	"github.com/JLX/smartfinance/internal/model"
	apperrors "github.com/JLX/smartfinance/internal/pkg/errors"
	"github.com/JLX/smartfinance/internal/repository"
)

type FavoriteService interface {
	Add(ctx context.Context, userID uint64, targetType string, targetID uint64) (*model.UserFavorite, error)
	Remove(ctx context.Context, id, userID uint64) error
	RemoveByTarget(ctx context.Context, userID uint64, targetType string, targetID uint64) error
	List(ctx context.Context, userID uint64) ([]model.UserFavorite, error)
	Check(ctx context.Context, userID uint64, targetType string, targetID uint64) (bool, error)
}

type favoriteService struct {
	favoriteRepo repository.FavoriteRepository
	stockRepo    repository.StockRepository
	fundRepo     repository.FundRepository
	cacheSvc     CacheService
}

func NewFavoriteService(favRepo repository.FavoriteRepository, stockRepo repository.StockRepository, fundRepo repository.FundRepository, cacheSvc CacheService) FavoriteService {
	return &favoriteService{
		favoriteRepo: favRepo,
		stockRepo:    stockRepo,
		fundRepo:     fundRepo,
		cacheSvc:     cacheSvc,
	}
}

func (s *favoriteService) Add(ctx context.Context, userID uint64, targetType string, targetID uint64) (*model.UserFavorite, error) {
	exists, _ := s.favoriteRepo.Exists(ctx, userID, targetType, targetID)
	if exists {
		return nil, apperrors.ErrDuplicateEntry
	}

	if targetType == "stock" {
		if _, err := s.stockRepo.FindByID(ctx, targetID); err != nil {
			return nil, apperrors.ErrNotFound
		}
	} else if targetType == "fund" {
		if _, err := s.fundRepo.FindByID(ctx, targetID); err != nil {
			return nil, apperrors.ErrNotFound
		}
	}

	fav := &model.UserFavorite{
		UserID:     userID,
		TargetType: targetType,
		TargetID:   targetID,
	}
	if err := s.favoriteRepo.Create(ctx, fav); err != nil {
		return nil, apperrors.ErrInternal
	}

	s.cacheSvc.Delete(ctx, fmt.Sprintf("user:favorites:%d", userID))
	return fav, nil
}

func (s *favoriteService) Remove(ctx context.Context, id, userID uint64) error {
	if err := s.favoriteRepo.Delete(ctx, id, userID); err != nil {
		return apperrors.ErrInternal
	}
	s.cacheSvc.Delete(ctx, fmt.Sprintf("user:favorites:%d", userID))
	return nil
}

func (s *favoriteService) RemoveByTarget(ctx context.Context, userID uint64, targetType string, targetID uint64) error {
	if err := s.favoriteRepo.DeleteByTarget(ctx, userID, targetType, targetID); err != nil {
		return apperrors.ErrInternal
	}
	s.cacheSvc.Delete(ctx, fmt.Sprintf("user:favorites:%d", userID))
	return nil
}

func (s *favoriteService) List(ctx context.Context, userID uint64) ([]model.UserFavorite, error) {
	return s.favoriteRepo.List(ctx, userID)
}

func (s *favoriteService) Check(ctx context.Context, userID uint64, targetType string, targetID uint64) (bool, error) {
	return s.favoriteRepo.Exists(ctx, userID, targetType, targetID)
}
