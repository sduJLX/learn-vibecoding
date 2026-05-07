package model

import "time"

type AnalysisRecord struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint64    `gorm:"index;not null" json:"user_id"`
	TargetType string    `gorm:"size:8;not null" json:"target_type"`
	TargetID   uint64    `gorm:"not null" json:"target_id"`
	Prompt     string    `gorm:"type:text;not null" json:"prompt"`
	Result     string    `gorm:"type:text;not null" json:"result"`
	ModelUsed  string    `gorm:"size:64;not null" json:"model_used"`
	TokensUsed int       `gorm:"default:0" json:"tokens_used"`
	LatencyMs  int       `gorm:"default:0" json:"latency_ms"`
	CreatedAt  time.Time `json:"created_at"`
}

func (AnalysisRecord) TableName() string { return "analysis_records" }
