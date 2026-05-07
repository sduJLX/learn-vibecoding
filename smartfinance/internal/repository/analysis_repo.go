package repository

import (
	"context"

	"github.com/JLX/smartfinance/internal/model"
	"gorm.io/gorm"
)

type AnalysisRepository interface {
	Create(ctx context.Context, record *model.AnalysisRecord) error
	FindByID(ctx context.Context, id uint64) (*model.AnalysisRecord, error)
	ListByUser(ctx context.Context, userID uint64, page, pageSize int) ([]model.AnalysisRecord, int64, error)
	Delete(ctx context.Context, id, userID uint64) error
}

type analysisRepo struct {
	db *gorm.DB
}

func NewAnalysisRepo(db *gorm.DB) AnalysisRepository {
	return &analysisRepo{db: db}
}

func (r *analysisRepo) Create(ctx context.Context, record *model.AnalysisRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *analysisRepo) FindByID(ctx context.Context, id uint64) (*model.AnalysisRecord, error) {
	var a model.AnalysisRecord
	err := r.db.WithContext(ctx).First(&a, id).Error
	return &a, err
}

func (r *analysisRepo) ListByUser(ctx context.Context, userID uint64, page, pageSize int) ([]model.AnalysisRecord, int64, error) {
	var records []model.AnalysisRecord
	var total int64
	query := r.db.WithContext(ctx).Model(&model.AnalysisRecord{}).Where("user_id = ?", userID)
	query.Count(&total)
	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&records).Error
	return records, total, err
}

func (r *analysisRepo) Delete(ctx context.Context, id, userID uint64) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&model.AnalysisRecord{}).Error
}
