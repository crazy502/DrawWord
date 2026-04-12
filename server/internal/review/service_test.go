package review

import (
	"testing"
	"time"
)

func TestNextIntervalAppliesRatingRules(t *testing.T) {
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

func TestNextReviewDateUsesUpdatedInterval(t *testing.T) {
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

func TestNextReviewDateSanitizesNonPositiveInterval(t *testing.T) {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}

	now := time.Date(2026, 4, 10, 23, 45, 0, 0, location)
	nextReview := NextReviewDate(now, -3, location)

	expected := time.Date(2026, 4, 11, 0, 0, 0, 0, location)
	if !nextReview.Equal(expected) {
		t.Fatalf("expected sanitized next review %s, got %s", expected, nextReview)
	}

	if nextReview.Before(normalizeDate(now, location)) {
		t.Fatalf("expected next review to stay on or after normalized current date, got %s", nextReview)
	}
}

func TestNextIntervalProgressesAcrossSequentialRatings(t *testing.T) {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}

	firstReviewedAt := time.Date(2026, 4, 10, 15, 30, 0, 0, location)

	intervalAfterKnown := NextInterval(1, RatingKnown)
	if intervalAfterKnown != 2 {
		t.Fatalf("expected first known rating to produce interval 2, got %d", intervalAfterKnown)
	}

	nextReviewAfterKnown := NextReviewDate(firstReviewedAt, intervalAfterKnown, location)
	expectedAfterKnown := time.Date(2026, 4, 12, 0, 0, 0, 0, location)
	if !nextReviewAfterKnown.Equal(expectedAfterKnown) {
		t.Fatalf("expected next review after known to be %s, got %s", expectedAfterKnown, nextReviewAfterKnown)
	}

	secondReviewedAt := time.Date(2026, 4, 12, 9, 0, 0, 0, location)
	intervalAfterVague := NextInterval(intervalAfterKnown, RatingVague)
	if intervalAfterVague != 3 {
		t.Fatalf("expected vague rating to increment interval to 3, got %d", intervalAfterVague)
	}

	nextReviewAfterVague := NextReviewDate(secondReviewedAt, intervalAfterVague, location)
	expectedAfterVague := time.Date(2026, 4, 15, 0, 0, 0, 0, location)
	if !nextReviewAfterVague.Equal(expectedAfterVague) {
		t.Fatalf("expected next review after vague to be %s, got %s", expectedAfterVague, nextReviewAfterVague)
	}

	thirdReviewedAt := time.Date(2026, 4, 15, 20, 0, 0, 0, location)
	intervalAfterUnknown := NextInterval(intervalAfterVague, RatingUnknown)
	if intervalAfterUnknown != 1 {
		t.Fatalf("expected unknown rating to reset interval to 1, got %d", intervalAfterUnknown)
	}

	nextReviewAfterUnknown := NextReviewDate(thirdReviewedAt, intervalAfterUnknown, location)
	expectedAfterUnknown := time.Date(2026, 4, 16, 0, 0, 0, 0, location)
	if !nextReviewAfterUnknown.Equal(expectedAfterUnknown) {
		t.Fatalf("expected next review after unknown to be %s, got %s", expectedAfterUnknown, nextReviewAfterUnknown)
	}
}
