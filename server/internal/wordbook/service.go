package wordbook

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	defaultTodayCount = 5
	maxTodayCount     = 20
)

type learnedWordsRepository interface {
	ListStoredWords(ctx context.Context) ([]string, error)
}

type Service struct {
	repo    learnedWordsRepository
	entries []Entry
	shuffle func([]Entry)
}

func NewService(repo learnedWordsRepository, dir string) (*Service, error) {
	entries, err := loadEntries(dir)
	if err != nil {
		return nil, err
	}

	return &Service{
		repo:    repo,
		entries: entries,
		shuffle: randomShuffle,
	}, nil
}

func (s *Service) GetToday(ctx context.Context, count int) ([]Entry, error) {
	learnedWords, err := s.repo.ListStoredWords(ctx)
	if err != nil {
		return nil, err
	}

	learnedSet := make(map[string]struct{}, len(learnedWords))
	for _, word := range learnedWords {
		normalized := normalizeWord(word)
		if normalized == "" {
			continue
		}
		learnedSet[normalized] = struct{}{}
	}

	candidates := make([]Entry, 0, len(s.entries))
	for _, entry := range s.entries {
		if _, exists := learnedSet[normalizeWord(entry.Word)]; exists {
			continue
		}
		candidates = append(candidates, entry)
	}

	if len(candidates) == 0 {
		return []Entry{}, nil
	}

	if s.shuffle != nil {
		s.shuffle(candidates)
	}

	limit := sanitizeCount(count)
	if limit > len(candidates) {
		limit = len(candidates)
	}

	return candidates[:limit], nil
}

func sanitizeCount(count int) int {
	if count <= 0 {
		return defaultTodayCount
	}
	if count > maxTodayCount {
		return maxTodayCount
	}
	return count
}

func randomShuffle(entries []Entry) {
	if len(entries) <= 1 {
		return
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rng.Shuffle(len(entries), func(i, j int) {
		entries[i], entries[j] = entries[j], entries[i]
	})
}

func loadEntries(dir string) ([]Entry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read wordbook dir: %w", err)
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		files = append(files, filepath.Join(dir, entry.Name()))
	}
	slices.Sort(files)

	allEntries := make([]Entry, 0)
	seen := make(map[string]struct{})
	for _, path := range files {
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read wordbook %s: %w", path, err)
		}

		var fileEntries []Entry
		if err := json.Unmarshal(content, &fileEntries); err != nil {
			return nil, fmt.Errorf("unmarshal wordbook %s: %w", path, err)
		}

		for _, item := range fileEntries {
			item.Word = strings.TrimSpace(item.Word)
			if item.Word == "" {
				continue
			}
			if item.Level == "" {
				item.Level = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
			}

			normalized := normalizeWord(item.Word)
			if _, exists := seen[normalized]; exists {
				continue
			}

			seen[normalized] = struct{}{}
			allEntries = append(allEntries, item)
		}
	}

	return allEntries, nil
}

func normalizeWord(word string) string {
	return strings.ToLower(strings.TrimSpace(word))
}
