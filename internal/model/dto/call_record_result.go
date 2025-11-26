package dto

import "time"

type CallRecordResult struct {
	ID                  string    `db:"id" json:"id"`
	CustomerID          string    `db:"customer_id" json:"customer_id""`
	CustomerName        string    `json:"customer_name"`
	CustomerPhoneNumber string    `json:"customer_phone_number"`
	CompanyID           string    `json:"company_id"`
	CompanyName         string    `json:"company_name"`
	SOPTemplateID       *string   `json:"sop_template_id"`
	CallTime            int       `json:"call_time"`
	TaskStatus          string    `json:"task_status"`
	CallNumbers         int       `json:"call_numbers"`
	DeptID              *string   `db:"dept_id" json:"dept_id"`
	UserID              *string   `db:"user_id" json:"user_id"`
	UserName            string    `json:"user_name"`
	RecordingURL        *string   `db:"recording_url" json:"recording_url"`
	StartedAt           time.Time `db:"started_at" json:"started_at" binding:"required"`
	CreatedAt           time.Time `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time `db:"updated_at" json:"updated_at"`
	TaskID              string    `json:"task_id"`
	Positive            int       `json:"positive"`
	Negative            int       `json:"negative"`
	Neutral             int       `json:"neutral"`
	IntentionPhase      string    `json:"intention_phase"`
}
