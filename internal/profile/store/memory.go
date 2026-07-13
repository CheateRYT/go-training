package store

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrNotFound = errors.New("not found")

type Profile struct {
	IdentityID string
	Nickname   string
	Bio        string
	AvatarURL  string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Store interface {
	Upsert(ctx context.Context, p Profile) (Profile, error)
	Get(ctx context.Context, identityID string) (Profile, error)
	GetBatch(ctx context.Context, ids []string) ([]Profile, error)
}

type Memory struct {
	mu   sync.RWMutex
	data map[string]Profile
}

func NewMemory() *Memory {
	return &Memory{data: make(map[string]Profile)}
}

func (m *Memory) Upsert(_ context.Context, p Profile) (Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	if existing, ok := m.data[p.IdentityID]; ok {
		p.CreatedAt = existing.CreatedAt
	} else {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	m.data[p.IdentityID] = p
	return p, nil
}

func (m *Memory) Get(_ context.Context, identityID string) (Profile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.data[identityID]
	if !ok {
		return Profile{}, ErrNotFound
	}
	return p, nil
}

func (m *Memory) GetBatch(_ context.Context, ids []string) ([]Profile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Profile, 0, len(ids))
	for _, id := range ids {
		if p, ok := m.data[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}
