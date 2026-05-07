package model

import "time"

type Stock struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Code          string    `gorm:"uniqueIndex;size:16;not null" json:"code"`
	Name          string    `gorm:"index;size:64;not null" json:"name"`
	Exchange      string    `gorm:"size:8;not null" json:"exchange"`
	Sector        string    `gorm:"index;size:64" json:"sector"`
	MarketCap     float64   `gorm:"type:decimal(20,2)" json:"market_cap"`
	TotalShares   float64   `gorm:"type:decimal(20,2)" json:"total_shares"`
	PERatio       float64   `gorm:"type:decimal(10,2)" json:"pe_ratio"`
	PBRatio       float64   `gorm:"type:decimal(10,2)" json:"pb_ratio"`
	DividendYield float64   `gorm:"type:decimal(5,4)" json:"dividend_yield"`
	Status        int       `gorm:"default:1" json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (Stock) TableName() string { return "stocks" }

type StockPrice struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	StockID   uint64    `gorm:"uniqueIndex:idx_sp_stock_date;not null" json:"stock_id"`
	Date      string    `gorm:"type:date;uniqueIndex:idx_sp_stock_date;not null" json:"date"`
	Open      float64   `gorm:"type:decimal(12,2);not null" json:"open"`
	Close     float64   `gorm:"type:decimal(12,2);not null" json:"close"`
	High      float64   `gorm:"type:decimal(12,2);not null" json:"high"`
	Low       float64   `gorm:"type:decimal(12,2);not null" json:"low"`
	Volume    int64     `gorm:"not null" json:"volume"`
	ChangePct float64   `gorm:"type:decimal(6,3)" json:"change_pct"`
	CreatedAt time.Time `json:"created_at"`
}

func (StockPrice) TableName() string { return "stock_prices" }
