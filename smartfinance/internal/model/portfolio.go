package model

import "time"

type Portfolio struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID         uint64    `gorm:"index;not null" json:"user_id"`
	Name           string    `gorm:"size:64" json:"name"`
	Description    string    `gorm:"size:255" json:"description"`
	TotalInvested  float64   `gorm:"type:decimal(16,2)" json:"total_invested"`
	CurrentValue   float64   `gorm:"type:decimal(16,2)" json:"current_value"`
	TotalPnl       float64   `gorm:"type:decimal(16,2)" json:"total_pnl"`
	PnlPercentage  float64   `gorm:"type:decimal(8,4)" json:"pnl_percentage"`
	Status         int       `gorm:"default:1" json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (Portfolio) TableName() string { return "portfolios" }

type TradeRecord struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	PortfolioID  uint64    `gorm:"index;not null" json:"portfolio_id"`
	TargetType   string    `gorm:"size:8;not null" json:"target_type"`
	TargetID     uint64    `gorm:"not null" json:"target_id"`
	TradeType    string    `gorm:"size:4;not null" json:"trade_type"`
	Quantity     float64   `gorm:"type:decimal(16,2);not null" json:"quantity"`
	Price        float64   `gorm:"type:decimal(12,4);not null" json:"price"`
	TotalAmount  float64   `gorm:"type:decimal(16,2);not null" json:"total_amount"`
	TradeDate    time.Time `gorm:"not null" json:"trade_date"`
	Fee          float64   `gorm:"type:decimal(12,2)" json:"fee"`
	Notes        string    `gorm:"size:255" json:"notes"`
	CreatedAt    time.Time `json:"created_at"`
}

func (TradeRecord) TableName() string { return "trade_records" }
