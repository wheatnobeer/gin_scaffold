package entity

import (
	"encoding/json"
	"time"
)

// NLPResult NLP分析结果表
type NLPResult struct {
	ID            int64           `db:"id" json:"id"`
	CallRecordID  int64           `db:"call_record_id" json:"call_record_id" binding:"required"`
	SOPTemplateID int64           `db:"sop_template_id" json:"sop_template_id" binding:"required"`
	NLPMetrics    json.RawMessage `db:"nlp_metrics" json:"nlp_metrics"` // NLP分析指标(JSON)
	CreatedAt     time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time       `db:"updated_at" json:"updated_at"`
}

type Emotion struct {
	Positive int `json:"positive"`
	Neutral  int `json:"neutral"`
	Negative int `json:"negative"`
}

// EmotionIntention 客户情绪和意图结构
type EmotionIntention struct {
	Emotion        *Emotion `json:"emotion"`         // 情绪分析
	IntentionPhase string   `json:"intention_phase"` // 意图阶段
}

// ImageIndicator 形象指标结构
type ImageIndicator struct {
	PScore     float64 `json:"p_score"`     // P维度得分
	IScore     float64 `json:"i_score"`     // I维度得分
	RScore     float64 `json:"r_score"`     // R维度得分
	HScore     float64 `json:"h_score"`     // H维度得分
	ImageScore float64 `json:"image_score"` // 形象总分
	TotalScore float64 `json:"total_score"` // 综合总分
}

// NLPMetricsData NLP分析指标数据结构
type NLPMetricsData struct {
	EmotionIntention *EmotionIntention `json:"emotion_intention,omitempty"` // 情绪和意图识别
	ImageIndicator   *ImageIndicator   `json:"image_indicator,omitempty"`   // 形象指标
	SalerScore       interface{}       `json:"saler_score,omitempty"`       // 销售打分
	Insight          interface{}       `json:"insight,omitempty"`           // 客户洞察
	CallSummary      interface{}       `json:"call_summary,omitempty"`      // 通话总结
	NextStrategy     interface{}       `json:"next_strategy,omitempty"`     // 跟进策略
}

// GetNLPMetrics 获取NLP分析指标数据
func (n *NLPResult) GetNLPMetrics() (*NLPMetricsData, error) {
	var data NLPMetricsData
	if len(n.NLPMetrics) == 0 {
		return &data, nil
	}
	err := json.Unmarshal(n.NLPMetrics, &data)
	return &data, err
}

// SetNLPMetrics 设置NLP分析指标数据
func (n *NLPResult) SetNLPMetrics(data *NLPMetricsData) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	n.NLPMetrics = bytes
	return nil
}
