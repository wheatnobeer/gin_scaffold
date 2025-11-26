package entity

import "time"

// SOPTemplate SOP模板表
type SOPTemplate struct {
	ID          int64     `db:"id" json:"id"`
	SceneID     int64     `db:"scene_id" json:"scene_id" binding:"required"`
	SOPName     string    `db:"sop_name" json:"sop_name" binding:"required"`
	Description *string   `db:"description" json:"description"`
	Status      int       `db:"status" json:"status"` // 0-停用, 1-启用
	TotalScore  int       `db:"total_score" json:"total_score" binding:"required"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

// SOPSection SOP章节表
type SOPSection struct {
	ID              int64     `db:"id" json:"id"`
	SOPTemplateID   int64     `db:"sop_template_id" json:"sop_template_id" binding:"required"`
	SectionName     string    `db:"section_name" json:"section_name" binding:"required"`
	SectionScore    int       `db:"section_score" json:"section_score" binding:"required"`
	ScoringStandard *string   `db:"scoring_standard" json:"scoring_standard"`
	Duration        *int      `db:"duration" json:"duration"` // 章节时长(秒)
	DisplayOrder    int       `db:"display_order" json:"display_order" binding:"required"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

// SOPQuestion SOP问题表
type SOPQuestion struct {
	ID              int64     `db:"id" json:"id"`
	SOPSectionID    int64     `db:"sop_section_id" json:"sop_section_id" binding:"required"`
	Title           string    `db:"title" json:"title" binding:"required"`
	Score           int       `db:"score" json:"score" binding:"required"`
	ScoringStandard *string   `db:"scoring_standard" json:"scoring_standard"`
	DeductionPoints *string   `db:"deduction_points" json:"deduction_points"`
	DisplayOrder    int       `db:"display_order" json:"display_order" binding:"required"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

// SOPSectionWithQuestions 带问题的章节
type SOPSectionWithQuestions struct {
	SOPSection
	Questions []SOPQuestion `json:"questions"`
}

// SOPTemplateWithDetails 完整的SOP模板（包含章节和问题）
type SOPTemplateWithDetails struct {
	SOPTemplate
	Sections []SOPSectionWithQuestions `json:"sections"`
}
