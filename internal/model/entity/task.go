package entity

import "time"

// Task 任务表
type Task struct {
	ID            int64     `db:"id" json:"id"`                         // 任务ID
	CallRecordID  int64     `db:"call_record_id" json:"call_record_id"` // 通话记录ID, 外键关联 call_record 表
	SopTemplateID *int64    `db:"sop_template_id" json:"sop_template_id"`
	DeptID        *int      `db:"dept_id" json:"dept_id"`
	Status        string    `db:"status" json:"status"`        // 任务状态 (例如: PENDING-待处理, PROCESSING-处理中, COMPLETED-已完成, FAILED-失败)
	CreatedAt     time.Time `db:"create_at" json:"created_at"` // 创建时间
	UpdatedAt     time.Time `db:"update_at" json:"updated_at"` // 更新时间
}
