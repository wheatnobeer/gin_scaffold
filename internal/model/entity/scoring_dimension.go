package entity

import "time"

// ScoringDimension 评分维度表
type ScoringDimension struct {
	ID        int64     `db:"id" json:"id"`
	SceneID   int64     `db:"scene_id" json:"scene_id" binding:"required"`
	Name      string    `db:"name" json:"name" binding:"required"`
	Weight    int       `db:"weight" json:"weight" binding:"required,min=1,max=100"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
