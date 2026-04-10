package card

import (
	"database/sql"
	"time"
)

type Card struct {
	ID             int64
	Word           string
	ImageData      string
	Interval       int
	NextReview     time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	LastReviewedAt sql.NullTime
}

type CreateCardInput struct {
	Word        string `json:"word"`
	ImageData   string `json:"imageData"`
	StrokeCount int    `json:"strokeCount"`
}

type CardResponse struct {
	ID             int64   `json:"id"`
	Word           string  `json:"word"`
	ImageData      string  `json:"imageData"`
	Interval       int     `json:"interval"`
	NextReview     string  `json:"nextReview"`
	CreatedAt      string  `json:"createdAt"`
	LastReviewedAt *string `json:"lastReviewedAt"`
}

func ToResponse(card Card) CardResponse {
	var lastReviewedAt *string
	if card.LastReviewedAt.Valid {
		value := card.LastReviewedAt.Time.Format(time.RFC3339)
		lastReviewedAt = &value
	}

	return CardResponse{
		ID:             card.ID,
		Word:           card.Word,
		ImageData:      card.ImageData,
		Interval:       card.Interval,
		NextReview:     card.NextReview.Format("2006-01-02"),
		CreatedAt:      card.CreatedAt.Format(time.RFC3339),
		LastReviewedAt: lastReviewedAt,
	}
}
