package card

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidWord      = errors.New("word is required")
	ErrInvalidImageData = errors.New("imageData is required or invalid")
	ErrNoDrawing        = errors.New("at least one drawing stroke is required")
)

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

func (s *Service) Create(ctx context.Context, input CreateCardInput) (Card, error) {
	word := strings.TrimSpace(input.Word)
	if word == "" {
		return Card{}, ErrInvalidWord
	}

	imageData := strings.TrimSpace(input.ImageData)
	if imageData == "" {
		return Card{}, ErrInvalidImageData
	}

	if input.StrokeCount <= 0 {
		return Card{}, ErrNoDrawing
	}

	if _, err := base64.StdEncoding.DecodeString(imageData); err != nil {
		return Card{}, ErrInvalidImageData
	}

	card := Card{
		Word:       word,
		ImageData:  imageData,
		Interval:   1,
		NextReview: normalizeDate(s.now(), s.location).AddDate(0, 0, 1),
	}

	return s.repo.Create(ctx, card)
}

func (s *Service) List(ctx context.Context) ([]Card, error) {
	return s.repo.List(ctx)
}

func (s *Service) GetByID(ctx context.Context, id int64) (Card, error) {
	return s.repo.GetByID(ctx, id)
}

func normalizeDate(now time.Time, location *time.Location) time.Time {
	if location == nil {
		location = time.Local
	}
	local := now.In(location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
}
