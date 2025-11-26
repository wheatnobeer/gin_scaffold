package request

// CreateSOPTemplateRequest 创建SOP模板请求
type CreateSOPTemplateRequest struct {
	SceneID     string                    `json:"scene_id" binding:"required"`
	SOPName     string                    `json:"sop_name" binding:"required"`
	Description *string                   `json:"description"`
	Status      *int                      `json:"status" binding:"oneof=0 1"` // 0-停用, 1-启用
	Sections    []CreateSOPSectionRequest `json:"sections" binding:"required"`
}

// CreateSOPSectionRequest 创建SOP章节请求
type CreateSOPSectionRequest struct {
	SectionName     string                     `json:"section_name" binding:"required"`
	SectionScore    int                        `json:"section_score" binding:"required"`
	ScoringStandard *string                    `json:"scoring_standard"`
	Duration        *int                       `json:"duration"` // 章节时长(秒)
	DisplayOrder    int                        `json:"display_order" binding:"required"`
	Questions       []CreateSOPQuestionRequest `json:"questions" binding:"required"`
}

// CreateSOPQuestionRequest 创建SOP问题请求
type CreateSOPQuestionRequest struct {
	Title           string  `json:"title" binding:"required"`
	Score           int     `json:"score" binding:"required"`
	ScoringStandard *string `json:"scoring_standard"`
	DeductionPoints *string `json:"deduction_points"`
	DisplayOrder    int     `json:"display_order" binding:"required"`
}

// UpdateSOPTemplateRequest 更新SOP模板请求
type UpdateSOPTemplateRequest struct {
	SceneID     string                    `json:"scene_id" binding:"required"`
	SOPName     string                    `json:"sop_name" binding:"required"`
	Description *string                   `json:"description"`
	Status      *int                      `json:"status" binding:"oneof=0 1"` // 0-停用, 1-启用
	Sections    []CreateSOPSectionRequest `json:"sections" binding:"required"`
}

// GetSOPTemplateListRequest 查询SOP模板列表请求
type GetSOPTemplateListRequest struct {
	Page     *int   `form:"page"`     // 页码,可选
	PageSize *int   `form:"pageSize"` // 每页数量,可选
	Name     string `form:"name"`     // SOP模板名称关键字(可选,模糊匹配)
	SceneID  string `form:"scene_id"` // 场景ID(可选,精确匹配)
	Status   string `form:"status"`   // 状态(可选,"0"-停用,"1"-启用)
}
