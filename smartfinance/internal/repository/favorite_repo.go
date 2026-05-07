package repository

import (
	"context"

	"github.com/JLX/smartfinance/internal/model"
	"gorm.io/gorm"
)

type FavoriteRepository interface {
	Create(ctx context.Context, fav *model.UserFavorite) error
	Delete(ctx context.Context, id, userID uint64) error
	DeleteByTarget(ctx context.Context, userID uint64, targetType string, targetID uint64) error
	List(ctx context.Context, userID uint64) ([]model.UserFavorite, error)
	Exists(ctx context.Context, userID uint64, targetType string, targetID uint64) (bool, error)
}

type favoriteRepo struct {
	db *gorm.DB
}

func NewFavoriteRepo(db *gorm.DB) FavoriteRepository {
	return &favoriteRepo{db: db}
}

func (r *favoriteRepo) Create(ctx context.Context, fav *model.UserFavorite) error {
	return r.db.WithContext(ctx).Create(fav).Error
}

func (r *favoriteRepo) Delete(ctx context.Context, id, userID uint64) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&model.UserFavorite{}).Error
}

func (r *favoriteRepo) DeleteByTarget(ctx context.Context, userID uint64, targetType string, targetID uint64) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND target_type = ? AND target_id = ?", userID, targetType, targetID).
		Delete(&model.UserFavorite{}).Error
}

func (r *favoriteRepo) List(ctx context.Context, userID uint64) ([]model.UserFavorite, error) {
	var favs []model.UserFavorite
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&favs).Error
	return favs, err
}

func (r *favoriteRepo) Exists(ctx context.Context, userID uint64, targetType string, targetID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.UserFavorite{}).
		Where("user_id = ? AND target_type = ? AND target_id = ?", userID, targetType, targetID).
		Count(&count).Error
	return count > 0, err
}
