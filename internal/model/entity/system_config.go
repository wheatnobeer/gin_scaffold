package entity

import "time"

// SystemConfig 系统配置表
type SystemConfig struct {
	ID        int64     `db:"id" json:"id"`
	Key       string    `db:"key" json:"key" binding:"required"`
	Value     *string   `db:"value" json:"value"`
	IsVisible bool      `db:"is_visible" json:"is_visible"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
