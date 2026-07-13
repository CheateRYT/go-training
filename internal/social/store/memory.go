package store

import (
	"context"
	"errors"
	"sync"
)

var ErrSelfFollow = errors.New("cannot follow yourself")

type Store interface {
	Follow(ctx context.Context, followerID, followeeID string) error
	Unfollow(ctx context.Context, followerID, followeeID string) error
	ListFollowing(ctx context.Context, identityID string, limit int, cursor string) ([]string, string, error)
	ListFollowers(ctx context.Context, identityID string, limit int, cursor string) ([]string, string, error)
	IsFollowing(ctx context.Context, followerID, followeeID string) bool
}

type Memory struct {
	mu        sync.RWMutex
	following map[string]map[string]struct{} // follower -> followees
	followers map[string]map[string]struct{} // followee -> followers
}

func NewMemory() *Memory {
	return &Memory{
		following: make(map[string]map[string]struct{}),
		followers: make(map[string]map[string]struct{}),
	}
}

func (m *Memory) Follow(_ context.Context, followerID, followeeID string) error {
	if followerID == followeeID {
		return ErrSelfFollow
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.following[followerID] == nil {
		m.following[followerID] = make(map[string]struct{})
	}
	if m.followers[followeeID] == nil {
		m.followers[followeeID] = make(map[string]struct{})
	}
	m.following[followerID][followeeID] = struct{}{}
	m.followers[followeeID][followerID] = struct{}{}
	return nil
}

func (m *Memory) Unfollow(_ context.Context, followerID, followeeID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.following[followerID], followeeID)
	delete(m.followers[followeeID], followerID)
	return nil
}

func (m *Memory) ListFollowing(_ context.Context, identityID string, limit int, cursor string) ([]string, string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return pageKeys(m.following[identityID], limit, cursor), "", nil
}

func (m *Memory) ListFollowers(_ context.Context, identityID string, limit int, cursor string) ([]string, string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return pageKeys(m.followers[identityID], limit, cursor), "", nil
}

func (m *Memory) IsFollowing(_ context.Context, followerID, followeeID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.following[followerID][followeeID]
	return ok
}

func pageKeys(set map[string]struct{}, limit int, cursor string) []string {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	out := make([]string, 0, limit)
	started := cursor == ""
	for id := range set {
		if !started {
			if id == cursor {
				started = true
			}
			continue
		}
		out = append(out, id)
		if len(out) == limit {
			break
		}
	}
	return out
}
