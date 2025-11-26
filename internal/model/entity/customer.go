package entity

import "time"

// Customer 客户表
type Customer struct {
	ID             int64     `db:"id" json:"id"`
	Name           *string   `db:"name" json:"name"`
	PhoneNumber    string    `db:"phone_number" json:"phone_number" binding:"required"`
	CustomerType   *string   `db:"customer_type" json:"customer_type"`     // 企业, 个人
	CustomerStatus *string   `db:"customer_status" json:"customer_status"` // 活跃, 不活跃
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}
