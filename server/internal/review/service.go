package review

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidRating = errors.New("rating must be one of: known, vague, unknown")

type Service struct {
	repo     Repository
	now      func() time.Time
	location *time.Location
}

func NewService(repo Repository, location *time.Location) *Service {
	return &Service{
		repo:     repo,
		now:      time.Now,
		location: location,
	}
}

func (s *Service) GetNext(ctx context.Context) (NextReviewResponse, error) {
	today := normalizeDate(s.now(), s.location)

	count, err := s.repo.CountDue(ctx, today)
	if err != nil {
		return NextReviewResponse{}, err
	}
	if count == 0 {
		return NextReviewResponse{Item: nil, DueCount: 0}, nil
	}

	card, err := s.repo.GetNextDue(ctx, today)
	if err != nil {
		return NextReviewResponse{}, err
	}

	return NextReviewResponse{
		Item: &NextReviewItem{
			ID:         card.ID,
			ImageData:  card.ImageData,
			NextReview: card.NextReview.Format("2006-01-02"),
		},
		DueCount: count,
	}, nil
}

func (s *Service) GetAnswer(ctx context.Context, cardID int64) (AnswerResponse, error) {
	word, err := s.repo.GetWordByID(ctx, cardID)
	if err != nil {
		return AnswerResponse{}, err
	}

	return AnswerResponse{
		ID:   cardID,
		Word: word,
	}, nil
}

func (s *Service) Grade(ctx context.Context, cardID int64, rating Rating) (GradeResponse, error) {
	if !isValidRating(rating) {
		return GradeResponse{}, ErrInvalidRating
	}

	currentInterval, err := s.repo.GetIntervalByID(ctx, cardID)
	if err != nil {
		return GradeResponse{}, err
	}

	nextInterval := NextInterval(currentInterval, rating)
	reviewedAt := s.now().In(s.safeLocation())
	nextReview := NextReviewDate(reviewedAt, nextInterval, s.location)

	if err := s.repo.ApplyGrade(ctx, ApplyGradeInput{
		CardID:         cardID,
		Rating:         rating,
		IntervalBefore: sanitizeInterval(currentInterval),
		IntervalAfter:  nextInterval,
		NextReview:     nextReview,
		ReviewedAt:     reviewedAt,
	}); err != nil {
		return GradeResponse{}, err
	}

	return GradeResponse{
		ID:         cardID,
		Rating:     rating,
		Interval:   nextInterval,
		NextReview: nextReview.Format("2006-01-02"),
	}, nil
}

func NextInterval(currentInterval int, rating Rating) int {
	current := sanitizeInterval(currentInterval)

	switch rating {
	case RatingKnown:
		return current * 2
	case RatingVague:
		return current + 1
	case RatingUnknown:
		return 1
	default:
		return current
	}
}

func NextReviewDate(now time.Time, interval int, location *time.Location) time.Time {
	return normalizeDate(now, location).AddDate(0, 0, sanitizeInterval(interval))
}

func normalizeDate(now time.Time, location *time.Location) time.Time {
	if location == nil {
		location = time.Local
	}
	local := now.In(location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
}

func (s *Service) safeLocation() *time.Location {
	if s.location == nil {
		return time.Local
	}
	return s.location
}

func sanitizeInterval(interval int) int {
	if interval <= 0 {
		return 1
	}
	return interval
}

func isValidRating(rating Rating) bool {
	switch rating {
	case RatingKnown, RatingVague, RatingUnknown:
		return true
	default:
		return false
	}
}
