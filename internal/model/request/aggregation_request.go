package request

import "encoding/json"

type GetAggregationResultListRequest struct {
	Page          int    `form:"page" binding:"omitempty,min=1"`              // 页码（默认1）
	PageSize      int    `form:"page_size" binding:"omitempty,min=1,max=100"` // 每页数量（默认10，最大100）
	CustomerName  string `form:"customer_name"`                               // 客户姓名（模糊匹配）
	CustomerPhone string `form:"customer_phone"`                              // 客户手机号（模糊匹配）
}

type UpdateAggregationResultRequest struct {
	CustomerID    *string         `json:"customer_id" binding:"required"`
	CustomerInfo  json.RawMessage `json:"customer_info" `
	CustomerImage json.RawMessage `json:"customer_image"`
	Aggregation   json.RawMessage `json:"aggregation"`
}
