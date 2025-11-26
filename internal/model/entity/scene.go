package entity

import "time"

// Scene 场景表
type Scene struct {
	ID            int64     `db:"id" json:"id"`
	Name          string    `db:"name" json:"name" binding:"required"`
	Description   *string   `db:"description" json:"description"`
	IndustryID    int64     `db:"industry_id" json:"industry_id" binding:"required"` // 行业ID
	Status        int       `db:"status" json:"status" binding:"required"`           // 状态: 0-停用, 1-启用
	LastUpdatedBy *int64    `db:"last_updated_by" json:"last_updated_by"`            // 最后更新人(user_id)
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}
