package dto

type EmotionIntention struct {
	Emotion struct {
		Neutral  int `json:"neutral"`
		Negative int `json:"negative"`
		Positive int `json:"positive"`
	} `json:"emotion"`
	Satisfaction      float64 `json:"satisfaction"`
	IntentionPhase    string  `json:"intention_phase"`
	BusinessIntention string  `json:"business_intention"`
}

type FullResponse struct {
	EmotionIntention EmotionIntention `json:"emotion_intention"`
}
