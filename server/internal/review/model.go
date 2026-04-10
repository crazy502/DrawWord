package review

type Rating string

const (
	RatingKnown   Rating = "known"
	RatingVague   Rating = "vague"
	RatingUnknown Rating = "unknown"
)

type NextReviewItem struct {
	ID         int64  `json:"id"`
	ImageData  string `json:"imageData"`
	NextReview string `json:"nextReview"`
}

type NextReviewResponse struct {
	Item     *NextReviewItem `json:"item"`
	DueCount int             `json:"dueCount"`
}

type AnswerResponse struct {
	ID   int64  `json:"id"`
	Word string `json:"word"`
}

type GradeRequest struct {
	Rating Rating `json:"rating"`
}

type GradeResponse struct {
	ID         int64  `json:"id"`
	Rating     Rating `json:"rating"`
	Interval   int    `json:"interval"`
	NextReview string `json:"nextReview"`
}
