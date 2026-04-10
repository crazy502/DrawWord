package review

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var ErrReviewCardNotFound = errors.New("review card not found")

type DueCard struct {
	ID         int64
	ImageData  string
	NextReview time.Time
}

type ApplyGradeInput struct {
	CardID         int64
	Rating         Rating
	IntervalBefore int
	IntervalAfter  int
	NextReview     time.Time
	ReviewedAt     time.Time
}

type Repository interface {
	CountDue(ctx context.Context, date time.Time) (int, error)
	GetNextDue(ctx context.Context, date time.Time) (DueCard, error)
	GetWordByID(ctx context.Context, cardID int64) (string, error)
	GetIntervalByID(ctx context.Context, cardID int64) (int, error)
	ApplyGrade(ctx context.Context, input ApplyGradeInput) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CountDue(ctx context.Context, date time.Time) (int, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*)
		 FROM cards
		 WHERE next_review <= ?`,
		date,
	)

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("count due cards: %w", err)
	}
	return count, nil
}

func (r *repository) GetNextDue(ctx context.Context, date time.Time) (DueCard, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, image_data, next_review
		 FROM cards
		 WHERE next_review <= ?
		 ORDER BY next_review ASC, id ASC
		 LIMIT 1`,
		date,
	)

	var card DueCard
	err := row.Scan(&card.ID, &card.ImageData, &card.NextReview)
	if errors.Is(err, sql.ErrNoRows) {
		return DueCard{}, ErrReviewCardNotFound
	}
	if err != nil {
		return DueCard{}, fmt.Errorf("get next due card: %w", err)
	}

	return card, nil
}

func (r *repository) GetWordByID(ctx context.Context, cardID int64) (string, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT word
		 FROM cards
		 WHERE id = ?`,
		cardID,
	)

	var word string
	err := row.Scan(&word)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrReviewCardNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get review answer: %w", err)
	}

	return word, nil
}

func (r *repository) GetIntervalByID(ctx context.Context, cardID int64) (int, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT review_interval
		 FROM cards
		 WHERE id = ?`,
		cardID,
	)

	var interval int
	err := row.Scan(&interval)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrReviewCardNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("get review interval: %w", err)
	}

	return interval, nil
}

func (r *repository) ApplyGrade(ctx context.Context, input ApplyGradeInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin review tx: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(
		ctx,
		`UPDATE cards
		 SET review_interval = ?, next_review = ?, last_reviewed_at = ?
		 WHERE id = ?`,
		input.IntervalAfter,
		input.NextReview,
		input.ReviewedAt,
		input.CardID,
	)
	if err != nil {
		return fmt.Errorf("update review card: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("review rows affected: %w", err)
	}
	if affected == 0 {
		return ErrReviewCardNotFound
	}

	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO review_logs (card_id, rating, interval_before, interval_after, reviewed_at)
		 VALUES (?, ?, ?, ?, ?)`,
		input.CardID,
		input.Rating,
		input.IntervalBefore,
		input.IntervalAfter,
		input.ReviewedAt,
	); err != nil {
		return fmt.Errorf("insert review log: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit review tx: %w", err)
	}

	return nil
}
