package guests

import (
	"context"
	"errors"
	"sync"

	"github.com/Ekosik7/Antheia/backend/internal/ids"
)

const DefaultMaxGuests = 10000

var ErrLimitReached = errors.New("guests: limit reached")

type Registry interface {
	Create(ctx context.Context) (string, error)
	Exists(ctx context.Context, id string) (bool, error)
}

type MemoryRegistry struct {
	mu  sync.RWMutex
	max int
	ids map[string]struct{}
}

func NewMemoryRegistry(max int) *MemoryRegistry {
	return &MemoryRegistry{max: max, ids: make(map[string]struct{})}
}

func (m *MemoryRegistry) Create(_ context.Context) (string, error) {
	id, err := ids.New()
	if err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.ids) >= m.max {
		return "", ErrLimitReached
	}
	m.ids[id] = struct{}{}
	return id, nil
}

func (m *MemoryRegistry) Exists(_ context.Context, id string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.ids[id]
	return ok, nil
}

func (m *MemoryRegistry) Add(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ids[id] = struct{}{}
}
