package request

type CustomerScoreRequest struct {
	CallRecordID         int64   `json:"call_record_id"`
	ActiveQueryTimes     int     `json:"active_query_times"`
	SalerQutoePriceTimes int     `json:"saler_qutoe_price_times"`
	HistorySimilarity    float64 `json:"history_similarity"`
	LossRisk             float64 `json:"loss_risk" binding:"gte=0,lte=1"`
	SopScore             float64 `json:"sop_score"`
}
