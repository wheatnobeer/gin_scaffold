package request

// UpdateASRRequest 更新ASR结果请求参数
type UpdateASRRequest struct {
	CallRecordId int64             `json:"call_record_id" binding:"required"`
	Result       map[string]string `json:"result"`
}
