package repository

import (
	"context"

	"github.com/JLX/smartfinance/internal/model"
	"gorm.io/gorm"
)

type FundRepository interface {
	Create(ctx context.Context, fund *model.Fund) error
	FindByID(ctx context.Context, id uint64) (*model.Fund, error)
	FindByCode(ctx context.Context, code string) (*model.Fund, error)
	List(ctx context.Context, page, pageSize int, filters map[string]string) ([]model.Fund, int64, error)
	Search(ctx context.Context, keyword string, page, pageSize int) ([]model.Fund, int64, error)
	GetNAVs(ctx context.Context, fundID uint64, limit int) ([]model.FundNav, error)
	CreateNAV(ctx context.Context, nav *model.FundNav) error
}

type fundRepo struct {
	db *gorm.DB
}

func NewFundRepo(db *gorm.DB) FundRepository {
	return &fundRepo{db: db}
}

func (r *fundRepo) Create(ctx context.Context, fund *model.Fund) error {
	return r.db.WithContext(ctx).Create(fund).Error
}

func (r *fundRepo) FindByID(ctx context.Context, id uint64) (*model.Fund, error) {
	var f model.Fund
	err := r.db.WithContext(ctx).First(&f, id).Error
	return &f, err
}

func (r *fundRepo) FindByCode(ctx context.Context, code string) (*model.Fund, error) {
	var f model.Fund
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&f).Error
	return &f, err
}

func (r *fundRepo) List(ctx context.Context, page, pageSize int, filters map[string]string) ([]model.Fund, int64, error) {
	var funds []model.Fund
	var total int64
	query := r.db.WithContext(ctx).Model(&model.Fund{}).Where("status = 1")
	if t, ok := filters["type"]; ok && t != "" {
		query = query.Where("type = ?", t)
	}
	query.Count(&total)
	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("id ASC").Find(&funds).Error
	return funds, total, err
}

func (r *fundRepo) Search(ctx context.Context, keyword string, page, pageSize int) ([]model.Fund, int64, error) {
	var funds []model.Fund
	var total int64
	like := "%" + keyword + "%"
	query := r.db.WithContext(ctx).Model(&model.Fund{}).
		Where("(code LIKE ? OR name LIKE ?) AND status = 1", like, like)
	query.Count(&total)
	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("id ASC").Find(&funds).Error
	return funds, total, err
}

func (r *fundRepo) GetNAVs(ctx context.Context, fundID uint64, limit int) ([]model.FundNav, error) {
	var navs []model.FundNav
	err := r.db.WithContext(ctx).
		Where("fund_id = ?", fundID).
		Order("date DESC").
		Limit(limit).
		Find(&navs).Error
	return navs, err
}

func (r *fundRepo) CreateNAV(ctx context.Context, nav *model.FundNav) error {
	return r.db.WithContext(ctx).Create(nav).Error
}
