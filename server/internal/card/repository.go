package card

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrCardNotFound = errors.New("card not found")

type Repository interface {
	Create(ctx context.Context, card Card) (Card, error)
	List(ctx context.Context) ([]Card, error)
	GetByID(ctx context.Context, id int64) (Card, error)
	ListStoredWords(ctx context.Context) ([]string, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, card Card) (Card, error) {
	result, err := r.db.ExecContext(
		ctx,
		`INSERT INTO cards (word, image_data, review_interval, next_review)
		 VALUES (?, ?, ?, ?)`,
		card.Word,
		card.ImageData,
		card.Interval,
		card.NextReview,
	)
	if err != nil {
		return Card{}, fmt.Errorf("insert card: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return Card{}, fmt.Errorf("get inserted card id: %w", err)
	}

	return r.GetByID(ctx, id)
}

func (r *repository) List(ctx context.Context) ([]Card, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, word, image_data, review_interval, next_review, created_at, updated_at, last_reviewed_at
		 FROM cards
		 ORDER BY created_at DESC, id DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list cards: %w", err)
	}
	defer rows.Close()

	cards := make([]Card, 0)
	for rows.Next() {
		card, err := scanCard(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cards: %w", err)
	}

	return cards, nil
}

func (r *repository) GetByID(ctx context.Context, id int64) (Card, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, word, image_data, review_interval, next_review, created_at, updated_at, last_reviewed_at
		 FROM cards
		 WHERE id = ?`,
		id,
	)

	card, err := scanCard(row)
	if err != nil {
		return Card{}, err
	}
	return card, nil
}

func (r *repository) ListStoredWords(ctx context.Context) ([]string, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT DISTINCT LOWER(word)
		 FROM cards`,
	)
	if err != nil {
		return nil, fmt.Errorf("list stored words: %w", err)
	}
	defer rows.Close()

	words := make([]string, 0)
	for rows.Next() {
		var word string
		if err := rows.Scan(&word); err != nil {
			return nil, fmt.Errorf("scan stored word: %w", err)
		}
		words = append(words, word)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stored words: %w", err)
	}

	return words, nil
}

type scannable interface {
	Scan(dest ...any) error
}

func scanCard(scanner scannable) (Card, error) {
	var card Card
	err := scanner.Scan(
		&card.ID,
		&card.Word,
		&card.ImageData,
		&card.Interval,
		&card.NextReview,
		&card.CreatedAt,
		&card.UpdatedAt,
		&card.LastReviewedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Card{}, ErrCardNotFound
	}
	if err != nil {
		return Card{}, fmt.Errorf("scan card: %w", err)
	}
	return card, nil
}
