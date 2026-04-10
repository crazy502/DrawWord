package review

import (
	"testing"
	"time"
)

func TestNextInterval(t *testing.T) {
	tests := []struct {
		name     string
		current  int
		rating   Rating
		expected int
	}{
		{name: "known doubles interval", current: 3, rating: RatingKnown, expected: 6},
		{name: "vague adds one", current: 3, rating: RatingVague, expected: 4},
		{name: "unknown resets to one", current: 5, rating: RatingUnknown, expected: 1},
		{name: "non-positive interval is normalized", current: 0, rating: RatingKnown, expected: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := NextInterval(tt.current, tt.rating)
			if actual != tt.expected {
				t.Fatalf("expected interval %d, got %d", tt.expected, actual)
			}
		})
	}
}

func TestNextReviewDate(t *testing.T) {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}

	now := time.Date(2026, 4, 10, 15, 30, 0, 0, location)
	nextReview := NextReviewDate(now, 3, location)

	expected := time.Date(2026, 4, 13, 0, 0, 0, 0, location)
	if !nextReview.Equal(expected) {
		t.Fatalf("expected %s, got %s", expected, nextReview)
	}
}
