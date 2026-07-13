package store

import (
	"context"
	"sort"
	"sync"
	"time"
)

type Item struct {
	PostID    string
	AuthorID  string
	CreatedAt time.Time
}

type Store interface {
	Ingest(ctx context.Context, item Item) error
	Discover(ctx context.Context, limit int, cursor string) ([]Item, string, error)
	Home(ctx context.Context, authorIDs []string, limit int, cursor string) ([]Item, string, error)
}

type Memory struct {
	mu    sync.RWMutex
	items []Item
}

func NewMemory() *Memory {
	return &Memory{items: make([]Item, 0, 256)}
}

func (m *Memory) Ingest(_ context.Context, item Item) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.items {
		if existing.PostID == item.PostID {
			return nil
		}
	}
	m.items = append(m.items, item)
	sort.Slice(m.items, func(i, j int) bool {
		return m.items[i].CreatedAt.After(m.items[j].CreatedAt)
	})
	return nil
}

func (m *Memory) Discover(_ context.Context, limit int, cursor string) ([]Item, string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return page(m.items, nil, limit, cursor)
}

func (m *Memory) Home(_ context.Context, authorIDs []string, limit int, cursor string) ([]Item, string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	allow := make(map[string]struct{}, len(authorIDs))
	for _, id := range authorIDs {
		allow[id] = struct{}{}
	}
	return page(m.items, allow, limit, cursor)
}

func page(items []Item, allow map[string]struct{}, limit int, cursor string) ([]Item, string, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	started := cursor == ""
	out := make([]Item, 0, limit)
	var next string
	for _, it := range items {
		if allow != nil {
			if _, ok := allow[it.AuthorID]; !ok {
				continue
			}
		}
		if !started {
			if it.PostID == cursor {
				started = true
			}
			continue
		}
		if len(out) == limit {
			next = it.PostID
			break
		}
		out = append(out, it)
	}
	return out, next, nil
}
