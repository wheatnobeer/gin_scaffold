package dto

import "time"

// SceneDetail 场景详情 DTO(包含行业名称)
type SceneDetail struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   *string   `json:"description"`
	IndustryID    string    `json:"industry_id"`     // 行业ID
	IndustryName  string    `json:"industry_name"`   // 行业名称(从外部接口获取)
	Status        int       `json:"status"`          // 状态: 0-停用, 1-启用
	LastUpdatedBy *string   `json:"last_updated_by"` // 最后更新人
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// SceneDetailListResp 场景详情列表响应
type SceneDetailListResp struct {
	Total int64         `json:"total"`
	List  []SceneDetail `json:"list"`
}
