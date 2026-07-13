package store

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrNotFound = errors.New("not found")

type Identity struct {
	ID           string
	RecoveryHash string
	CreatedAt    time.Time
}

type Store interface {
	Create(ctx context.Context, id, recoveryHash string) (Identity, error)
	GetByRecoveryHash(ctx context.Context, hash string) (Identity, error)
	Get(ctx context.Context, id string) (Identity, error)
	RotateRecoveryHash(ctx context.Context, id, newHash string) error
}

type Memory struct {
	mu     sync.RWMutex
	byID   map[string]Identity
	byHash map[string]string
}

func NewMemory() *Memory {
	return &Memory{
		byID:   make(map[string]Identity),
		byHash: make(map[string]string),
	}
}

func (m *Memory) Create(_ context.Context, id, recoveryHash string) (Identity, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ident := Identity{ID: id, RecoveryHash: recoveryHash, CreatedAt: time.Now().UTC()}
	m.byID[id] = ident
	m.byHash[recoveryHash] = id
	return ident, nil
}

func (m *Memory) GetByRecoveryHash(_ context.Context, hash string) (Identity, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.byHash[hash]
	if !ok {
		return Identity{}, ErrNotFound
	}
	return m.byID[id], nil
}

func (m *Memory) Get(_ context.Context, id string) (Identity, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ident, ok := m.byID[id]
	if !ok {
		return Identity{}, ErrNotFound
	}
	return ident, nil
}

func (m *Memory) RotateRecoveryHash(_ context.Context, id, newHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ident, ok := m.byID[id]
	if !ok {
		return ErrNotFound
	}
	delete(m.byHash, ident.RecoveryHash)
	ident.RecoveryHash = newHash
	m.byID[id] = ident
	m.byHash[newHash] = id
	return nil
}
