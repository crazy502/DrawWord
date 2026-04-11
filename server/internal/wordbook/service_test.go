package wordbook

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

type stubLearnedWordsRepository struct {
	words []string
}

func (s stubLearnedWordsRepository) ListStoredWords(context.Context) ([]string, error) {
	return s.words, nil
}

func TestGetTodayFiltersLearnedWordsCaseInsensitive(t *testing.T) {
	dir := t.TempDir()
	content := `[
		{"word":"Apple","level":"starter","drawable_score":1},
		{"word":"banana","level":"starter","drawable_score":1},
		{"word":"dog","level":"starter","drawable_score":1}
	]`

	path := filepath.Join(dir, "starter.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write wordbook: %v", err)
	}

	service, err := NewService(stubLearnedWordsRepository{
		words: []string{"apple"},
	}, dir)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	words, err := service.GetToday(context.Background(), 5)
	if err != nil {
		t.Fatalf("get today: %v", err)
	}

	if len(words) != 2 {
		t.Fatalf("expected 2 words, got %d", len(words))
	}

	for _, item := range words {
		if normalizeWord(item.Word) == "apple" {
			t.Fatalf("expected learned word to be filtered")
		}
	}
}

func TestLoadEntriesDeduplicatesWords(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "starter.json"), []byte(`[
		{"word":"banana","level":"starter","drawable_score":1},
		{"word":" Banana ","level":"starter","drawable_score":1},
		{"word":"dog","level":"starter","drawable_score":1}
	]`), 0o644); err != nil {
		t.Fatalf("write wordbook: %v", err)
	}

	entries, err := loadEntries(dir)
	if err != nil {
		t.Fatalf("load entries: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 unique entries, got %d", len(entries))
	}
}

func TestLoadEntriesIgnoresNonJSONFiles(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "starter.json"), []byte(`[
		{"word":"banana","level":"starter","drawable_score":1}
	]`), 0o644); err != nil {
		t.Fatalf("write json wordbook: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, "english-word-list-total.csv"), []byte("1;banana;100"), 0o644); err != nil {
		t.Fatalf("write csv source: %v", err)
	}

	entries, err := loadEntries(dir)
	if err != nil {
		t.Fatalf("load entries: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("expected only json entries to be loaded, got %d", len(entries))
	}
}
