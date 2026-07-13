package store

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
)

type Post struct {
	ID        string
	AuthorID  string
	Body      string
	CreatedAt time.Time
}

type Store interface {
	Create(ctx context.Context, p Post) (Post, error)
	Get(ctx context.Context, id string) (Post, error)
	Delete(ctx context.Context, id, requesterID string) error
	ListByAuthor(ctx context.Context, authorID string, limit int, cursor string) ([]Post, string, error)
	GetBatch(ctx context.Context, ids []string) ([]Post, error)
	Like(ctx context.Context, postID, identityID string) (int64, error)
	Unlike(ctx context.Context, postID, identityID string) (int64, error)
	LikeCount(ctx context.Context, postID string) int64
	LikedBy(ctx context.Context, postID, identityID string) bool
}

type Memory struct {
	mu    sync.RWMutex
	posts map[string]Post
	likes map[string]map[string]struct{} // postID -> set of identityIDs
	order []string
}

func NewMemory() *Memory {
	return &Memory{
		posts: make(map[string]Post),
		likes: make(map[string]map[string]struct{}),
	}
}

func (m *Memory) Create(_ context.Context, p Post) (Post, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now().UTC()
	}
	m.posts[p.ID] = p
	m.likes[p.ID] = make(map[string]struct{})
	m.order = append([]string{p.ID}, m.order...)
	return p, nil
}

func (m *Memory) Get(_ context.Context, id string) (Post, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.posts[id]
	if !ok {
		return Post{}, ErrNotFound
	}
	return p, nil
}

func (m *Memory) Delete(_ context.Context, id, requesterID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.posts[id]
	if !ok {
		return ErrNotFound
	}
	if p.AuthorID != requesterID {
		return ErrForbidden
	}
	delete(m.posts, id)
	delete(m.likes, id)
	filtered := m.order[:0]
	for _, pid := range m.order {
		if pid != id {
			filtered = append(filtered, pid)
		}
	}
	m.order = filtered
	return nil
}

func (m *Memory) ListByAuthor(_ context.Context, authorID string, limit int, cursor string) ([]Post, string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	started := cursor == ""
	out := make([]Post, 0, limit)
	var next string
	for _, id := range m.order {
		if !started {
			if id == cursor {
				started = true
			}
			continue
		}
		p := m.posts[id]
		if p.AuthorID != authorID {
			continue
		}
		if len(out) == limit {
			next = id
			break
		}
		out = append(out, p)
	}
	return out, next, nil
}

func (m *Memory) GetBatch(_ context.Context, ids []string) ([]Post, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Post, 0, len(ids))
	for _, id := range ids {
		if p, ok := m.posts[id]; ok {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func (m *Memory) Like(_ context.Context, postID, identityID string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.posts[postID]; !ok {
		return 0, ErrNotFound
	}
	if m.likes[postID] == nil {
		m.likes[postID] = make(map[string]struct{})
	}
	m.likes[postID][identityID] = struct{}{}
	return int64(len(m.likes[postID])), nil
}

func (m *Memory) Unlike(_ context.Context, postID, identityID string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.posts[postID]; !ok {
		return 0, ErrNotFound
	}
	delete(m.likes[postID], identityID)
	return int64(len(m.likes[postID])), nil
}

func (m *Memory) LikeCount(_ context.Context, postID string) int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return int64(len(m.likes[postID]))
}

func (m *Memory) LikedBy(_ context.Context, postID, identityID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.likes[postID][identityID]
	return ok
}
