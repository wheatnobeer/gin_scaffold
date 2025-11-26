package request

import (
	"encoding/json"
	// "strconv"
	// "errors"
)

type GetNlpResultListRequest struct {
	CustomerID *string `form:"customer_id" binding:"required"`
	Page       int     `form:"page" binding:"omitempty,min=1"`              // 页码（默认1）
	PageSize   int     `form:"page_size" binding:"omitempty,min=1,max=100"` // 每页数量（默认10，最大100）
}

type CreateNLPResultRequest struct {
	CallRecordID     *string         `json:"call_record_id" binding:"required"`
	SopTemplateID    *string         `json:"sop_template_id" binding:"required"`
	Insight          json.RawMessage `json:"insight"`
	EmotionIntention json.RawMessage `json:"emotion_intention"`
	SummaryStrategy  json.RawMessage `json:"summary_strategy"`
	SalerScore       json.RawMessage `json:"saler_score"`
	SopScore         json.RawMessage `json:"sop_score"`
	SopFragments     json.RawMessage `json:"sop_fragments"`
	SopStepHit       json.RawMessage `json:"sop_step_hit"`
	ImageIndicator   json.RawMessage `json:"image_indicator"`
}

// CreateNLPResultRequestFlex is a flexible version that accepts call_record_id as either string or number
// type CreateNLPResultRequestFlex struct {
// 	CallRecordID       any            `json:"call_record_id"` // Accepts both string and number
// 	SopTemplateID      *int            `json:"sop_template_id" binding:"required"`
// 	Insight            json.RawMessage `json:"insight"`
// 	EmotionIntention   json.RawMessage `json:"emotion_intention"`
// 	SummaryStrategy    json.RawMessage `json:"summary_strategy"`
// 	SalerScore         json.RawMessage `json:"saler_score"`
// 	SopScore           json.RawMessage `json:"sop_score"`
// 	SopFragments       json.RawMessage `json:"sop_fragments"`
// 	SopStepHit         json.RawMessage `json:"sop_step_hit"`
// 	ImageIndicator     json.RawMessage `json:"image_indicator"`
// }

// ToCreateNLPResultRequest converts the flex request to the standard format
// func (r *CreateNLPResultRequestFlex) ToCreateNLPResultRequest() (*CreateNLPResultRequest, error) {
// 	var callRecordID *int64

// 	switch v := r.CallRecordID.(type) {
// 	case float64:
// 		// JSON numbers are unmarshaled as float64
// 		id := int64(v)
// 		callRecordID = &id
// 	case int:
// 		id := int64(v)
// 		callRecordID = &id
// 	case int64:
// 		callRecordID = &v
// 	case string:
// 		id, err := strconv.ParseInt(v, 10, 64)
// 		if err != nil {
// 			return nil, errors.New("call_record_id must be a valid integer")
// 		}
// 		callRecordID = &id
// 	default:
// 		return nil, errors.New("call_record_id must be a valid integer")
// 	}

// 	return &CreateNLPResultRequest{
// 		CallRecordID:     callRecordID,
// 		SopTemplateID:    r.SopTemplateID,
// 		Insight:          r.Insight,
// 		EmotionIntention: r.EmotionIntention,
// 		SummaryStrategy:  r.SummaryStrategy,
// 		SalerScore:       r.SalerScore,
// 		SopScore:         r.SopScore,
// 		SopFragments:     r.SopFragments,
// 		SopStepHit:       r.SopStepHit,
// 		ImageIndicator:   r.ImageIndicator,
// 	}, nil
// }
