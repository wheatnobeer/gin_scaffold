package request

import "time"

// CreateTaskRequest 创建任务请求参数
type CreateTaskRequest struct {
	CallRecordId  string     `json:"call_record_id" binding:"required"`
	CustomerID    string     `json:"customer_id" binding:"required"`
	DeptID        string     `json:"dept_id" binding:"required"`
	UserID        string     `json:"user_id" binding:"required"`
	RecordingURL  string     `json:"recording_url" binding:"required"`
	StartedAt     *time.Time `json:"started_at"`
	SopTemplateId string     `json:"sop_template_id" binding:"required"`
}
