package dto

import "time"

// TaskWithRelations 任务 DTO（用于业务逻辑层，包含实际使用的字段和关联字段）
type TaskWithRelations struct {
	ID            string     `db:"id" json:"id"`                           // 生成的任务id
	CallRecordID  string     `db:"call_record_id" json:"call_record_id"`   // 通话记录id
	DeptID        *string    `db:"dept_id" json:"dept_id"`                 // 部门ID（从 call_record 表关联获取）
	SopTemplateID *string    `db:"sop_template_id" json:"sop_template_id"` // 任务使用的通话模版id（从 nlp_result 表关联获取，允许为空）
	Status        string     `db:"status" json:"status"`                   // 任务状态
	CreateAt      *time.Time `db:"create_at" json:"create_at"`             // 创建时间
	UpdateAt      *time.Time `db:"update_at" json:"update_at"`             // 更新时间
}
