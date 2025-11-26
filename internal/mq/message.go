package mq

// ASRTask ASR 任务消息
type ASRTask struct {
	TaskID       string `json:"task_id"`
	CallRecordID string `json:"call_record_id"`
	AudioURL     string `json:"audio_url"`
}

// NLPTask NLP 任务消息
type NLPTask struct {
	TaskID       string `json:"task_id"`
	CallRecordID string `json:"call_record_id"`
	ASRResultID  string `json:"asr_result_id"`
}

// AggregationTask 聚合任务消息
type AggregationTask struct {
	TaskID       string `json:"task_id"`
	CallRecordID string `json:"call_record_id"`
	NLPResultID  string `json:"nlp_result_id"`
}
