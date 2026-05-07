package model

import "time"

type Fund struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Code          string    `gorm:"uniqueIndex;size:16;not null" json:"code"`
	Name          string    `gorm:"index;size:128;not null" json:"name"`
	Type          string    `gorm:"index;size:32;not null" json:"type"`
	FundManager   string    `gorm:"size:64" json:"fund_manager"`
	ManagementFee float64   `gorm:"type:decimal(5,4)" json:"management_fee"`
	InceptionDate *string   `gorm:"type:date" json:"inception_date"`
	FundSize      float64   `gorm:"type:decimal(20,2)" json:"fund_size"`
	Status        int       `gorm:"default:1" json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (Fund) TableName() string { return "funds" }

type FundNav struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	FundID         uint64    `gorm:"uniqueIndex:idx_fn_fund_date;not null" json:"fund_id"`
	Date           string    `gorm:"type:date;uniqueIndex:idx_fn_fund_date;not null" json:"date"`
	NAV            float64   `gorm:"type:decimal(12,4);not null" json:"nav"`
	AccumulatedNAV float64   `gorm:"type:decimal(12,4);not null" json:"accumulated_nav"`
	DailyReturn    float64   `gorm:"type:decimal(6,4)" json:"daily_return"`
	CreatedAt      time.Time `json:"created_at"`
}

func (FundNav) TableName() string { return "fund_navs" }
