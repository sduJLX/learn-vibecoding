package model

import "time"

type UserFavorite struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint64    `gorm:"uniqueIndex:idx_uf_user_target;not null" json:"user_id"`
	TargetType string    `gorm:"size:8;uniqueIndex:idx_uf_user_target;not null" json:"target_type"`
	TargetID   uint64    `gorm:"uniqueIndex:idx_uf_user_target;not null" json:"target_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func (UserFavorite) TableName() string { return "user_favorites" }
