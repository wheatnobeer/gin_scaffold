package entity

import "time"

// AsrResult ASR识别结果表
type AsrResult struct {
	ID           int64     `db:"id" json:"id"`                         // ASR记录ID
	CallRecordID int64     `db:"call_record_id" json:"call_record_id"` // 通话记录ID, 外键关联 call_record 表
	SpeakerRaw   int       `db:"speaker_raw" json:"speaker_raw"`       // ASR输出的说话人标识
	SpeakerType  string    `db:"speaker_type" json:"speaker_type"`     // 说话对象 (例如: SALER-销售, CUSTOMER-客户)
	Content      *string   `db:"content" json:"content"`               // 识别出的说话内容
	StartTime    float64   `db:"start_time" json:"start_time"`         // 该段对话在通话中的开始时间（秒）
	EndTime      float64   `db:"end_time" json:"end_time"`             // 该段对话在通话中的结束时间（秒）
	CreatedAt    time.Time `db:"create_at" json:"created_at"`          // 创建时间
	UpdatedAt    time.Time `db:"update_at" json:"updated_at"`          // 更新时间
}
