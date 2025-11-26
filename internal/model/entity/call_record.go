package entity

import "time"

// CallRecord 通话记录表
type CallRecord struct {
	ID           int64     `db:"id" json:"id"`
	CustomerID   *int64    `db:"customer_id" json:"customer_id" binding:"required"`
	DeptID       *int64    `db:"dept_id" json:"dept_id"`
	UserID       *int64    `db:"user_id" json:"user_id"`
	RecordingURL *string   `db:"recording_url" json:"recording_url"`
	StartedAt    time.Time `db:"started_at" json:"started_at" binding:"required"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}
