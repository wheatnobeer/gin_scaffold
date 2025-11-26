package request

import "salesaiagent/internal/model/enum"

// CreateSceneRequest 创建场景请求
type CreateSceneRequest struct {
	Name          string  `json:"name" binding:"required"`
	Description   *string `json:"description"`
	IndustryID    string  `json:"industry_id" binding:"required"` // 行业ID
	Status        int     `json:"status" binding:"oneof=0 1"`     // 状态: 0-停用, 1-启用
	LastUpdatedBy *string `json:"last_updated_by"`                // 最后更新人
}

// UpdateSceneRequest 更新场景请求
type UpdateSceneRequest struct {
	Name          string  `json:"name" binding:"required"`
	Description   *string `json:"description"`
	IndustryID    string  `json:"industry_id" binding:"required"` // 行业ID
	Status        int     `json:"status" binding:"oneof=0 1"`     // 状态: 0-停用, 1-启用
	LastUpdatedBy *string `json:"last_updated_by"`                // 最后更新人
}

// GetSceneListRequest 查询场景列表请求
type GetSceneListRequest struct {
	Page     *int    `form:"page"`     // 页码,可选
	PageSize *int    `form:"pageSize"` // 每页数量,可选
	Name     *string `form:"name"`     // 场景名称模糊搜索,可选
	Status   *string `form:"status"`   // 状态筛选: "0"-停用, "1"-启用,可选
}

// ValidateSceneStatus 验证场景状态
func ValidateSceneStatus(status int) bool {
	return status == enum.StatusEnabled || status == enum.StatusDisabled
}
