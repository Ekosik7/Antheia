package preferences

import (
	"context"
	"sync"
)

type Repository interface {
	Get(ctx context.Context, ownerID string) (Profile, bool, error)
	Save(ctx context.Context, ownerID string, p Profile) error
}

type MemoryRepository struct {
	mu       sync.RWMutex
	profiles map[string]Profile
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{profiles: make(map[string]Profile)}
}

func (m *MemoryRepository) Get(_ context.Context, ownerID string) (Profile, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.profiles[ownerID]
	if !ok {
		return Profile{}, false, nil
	}
	return clone(p), true, nil
}

func (m *MemoryRepository) Save(_ context.Context, ownerID string, p Profile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles[ownerID] = clone(p)
	return nil
}

func clone(p Profile) Profile {
	p.Styles = append([]string(nil), p.Styles...)
	p.PreferredColors = append([]string(nil), p.PreferredColors...)
	p.DislikedColors = append([]string(nil), p.DislikedColors...)
	return p
}
