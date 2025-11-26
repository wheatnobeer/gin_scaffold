package entity

import (
	"encoding/json"
	"time"
)

// AggregationResult 聚合报告表
type AggregationResult struct {
	ID                int64           `db:"id" json:"id"`
	CustomerID        int64           `db:"customer_id" json:"customer_id" binding:"required"`
	Name              string          `db:"name" json:"name" binding:"required"`
	Description       *string         `db:"description" json:"description"`
	AggregatedMetrics json.RawMessage `db:"aggregated_metrics" json:"aggregated_metrics"`
	CreatedAt         time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time       `db:"updated_at" json:"updated_at"`
}

// AggregatedMetricsData 聚合指标数据结构
type AggregatedMetricsData struct {
	// TODO: 待定义具体字段
}

// GetAggregatedMetrics 获取聚合指标数据
func (a *AggregationResult) GetAggregatedMetrics() (*AggregatedMetricsData, error) {
	var metrics AggregatedMetricsData
	if len(a.AggregatedMetrics) == 0 {
		return &metrics, nil
	}
	err := json.Unmarshal(a.AggregatedMetrics, &metrics)
	return &metrics, err
}

// SetAggregatedMetrics 设置聚合指标数据
func (a *AggregationResult) SetAggregatedMetrics(metrics *AggregatedMetricsData) error {
	data, err := json.Marshal(metrics)
	if err != nil {
		return err
	}
	a.AggregatedMetrics = data
	return nil
}
