package entity

import "time"

type Config struct {
	Id         int       `db:"id" json:"id" binding:"required"`
	Key        string    `db:"key" json:"key" binding:"required"`
	Value      string    `db:"value" json:"value" binding:"required"`
	IsVisiable int8      `db:"is_visiable" binding:"oneof=0 1"`
	CreateAt   time.Time `db:"create_at"`
	UpdateAt   time.Time `db:"update_at"`
}
