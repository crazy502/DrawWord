package wordbook

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type stubLearnedWordsRepository struct {
	words []string
}

func (s stubLearnedWordsRepository) ListStoredWords(context.Context) ([]string, error) {
	return s.words, nil
}

func TestGetTodayFiltersLearnedWordsCaseInsensitiveAndPreservesOrderWhenShuffleDisabled(t *testing.T) {
	dir := t.TempDir()
	writeWordbookFile(t, dir, "starter.json", `[
		{"word":"Apple","level":"starter","drawable_score":1},
		{"word":"banana","level":"starter","drawable_score":1},
		{"word":"dog","level":"starter","drawable_score":1}
	]`)

	service := newDeterministicService(t, dir, []string{"apple"})

	words, err := service.GetToday(context.Background(), 5)
	if err != nil {
		t.Fatalf("get today: %v", err)
	}

	if len(words) != 2 {
		t.Fatalf("expected 2 words, got %d", len(words))
	}

	if actual := entryWords(words); !slices.Equal(actual, []string{"banana", "dog"}) {
		t.Fatalf("expected filtered words to preserve original order, got %v", actual)
	}
}

func TestGetTodayRespectsCountWhenShuffleDisabled(t *testing.T) {
	dir := t.TempDir()
	writeWordbookFile(t, dir, "starter.json", `[
		{"word":"apple","level":"starter","drawable_score":1},
		{"word":"banana","level":"starter","drawable_score":1},
		{"word":"dog","level":"starter","drawable_score":1}
	]`)

	service := newDeterministicService(t, dir, nil)

	words, err := service.GetToday(context.Background(), 2)
	if err != nil {
		t.Fatalf("get today: %v", err)
	}

	if actual := entryWords(words); !slices.Equal(actual, []string{"apple", "banana"}) {
		t.Fatalf("expected count-limited words to be [apple banana], got %v", actual)
	}
}

func TestGetTodayReturnsUniqueWords(t *testing.T) {
	dir := t.TempDir()
	writeWordbookFile(t, dir, "starter.json", `[
		{"word":"banana","level":"starter","drawable_score":1},
		{"word":"dog","level":"starter","drawable_score":1}
	]`)
	writeWordbookFile(t, dir, "animals.json", `[
		{"word":" Banana ","level":"animals","drawable_score":2},
		{"word":"cat","level":"animals","drawable_score":1}
	]`)

	service := newDeterministicService(t, dir, nil)

	words, err := service.GetToday(context.Background(), 10)
	if err != nil {
		t.Fatalf("get today: %v", err)
	}

	seen := make(map[string]struct{}, len(words))
	for _, item := range words {
		normalized := normalizeWord(item.Word)
		if _, exists := seen[normalized]; exists {
			t.Fatalf("expected returned words to be unique, got duplicate %q", item.Word)
		}
		seen[normalized] = struct{}{}
	}

	if actual := entryWords(words); !slices.Equal(actual, []string{"banana", "cat", "dog"}) {
		t.Fatalf("expected unique words after loading, got %v", actual)
	}
}

func TestGetTodayReturnsAllRemainingWhenCandidatesAreFewerThanCount(t *testing.T) {
	dir := t.TempDir()
	writeWordbookFile(t, dir, "starter.json", `[
		{"word":"apple","level":"starter","drawable_score":1},
		{"word":"banana","level":"starter","drawable_score":1},
		{"word":"dog","level":"starter","drawable_score":1}
	]`)

	service := newDeterministicService(t, dir, []string{"apple"})

	words, err := service.GetToday(context.Background(), 5)
	if err != nil {
		t.Fatalf("get today: %v", err)
	}

	if actual := entryWords(words); !slices.Equal(actual, []string{"banana", "dog"}) {
		t.Fatalf("expected all remaining words to be returned, got %v", actual)
	}
}

func TestGetTodayReturnsEmptyWhenNoCandidatesRemain(t *testing.T) {
	dir := t.TempDir()
	writeWordbookFile(t, dir, "starter.json", `[
		{"word":"apple","level":"starter","drawable_score":1},
		{"word":"banana","level":"starter","drawable_score":1}
	]`)

	service := newDeterministicService(t, dir, []string{"APPLE", "banana"})

	words, err := service.GetToday(context.Background(), 5)
	if err != nil {
		t.Fatalf("get today: %v", err)
	}

	if len(words) != 0 {
		t.Fatalf("expected no recommendable words, got %d", len(words))
	}
}

func TestLoadEntriesDeduplicatesWords(t *testing.T) {
	dir := t.TempDir()
	writeWordbookFile(t, dir, "starter.json", `[
		{"word":"banana","level":"starter","drawable_score":1},
		{"word":" Banana ","level":"starter","drawable_score":1},
		{"word":"dog","level":"starter","drawable_score":1}
	]`)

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

	writeWordbookFile(t, dir, "starter.json", `[
		{"word":"banana","level":"starter","drawable_score":1}
	]`)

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

func newDeterministicService(t *testing.T, dir string, learnedWords []string) *Service {
	t.Helper()

	service, err := NewService(stubLearnedWordsRepository{words: learnedWords}, dir)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	service.shuffle = func([]Entry) {}
	return service
}

func writeWordbookFile(t *testing.T, dir, name, content string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("write wordbook %s: %v", name, err)
	}
}

func entryWords(entries []Entry) []string {
	words := make([]string, 0, len(entries))
	for _, entry := range entries {
		words = append(words, normalizeWord(entry.Word))
	}
	return words
}
