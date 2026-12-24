package consent

import (
	"context"
	"sync"
	"time"
)

type Consent struct {
	PhotoProcessing bool       `json:"photoProcessing"`
	UpdatedAt       *time.Time `json:"updatedAt"`
}

type Repository interface {
	Get(ctx context.Context, ownerID string) (Consent, error)
	Save(ctx context.Context, ownerID string, c Consent) error
}

type MemoryRepository struct {
	mu       sync.RWMutex
	consents map[string]Consent
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{consents: make(map[string]Consent)}
}

func (m *MemoryRepository) Get(_ context.Context, ownerID string) (Consent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return clone(m.consents[ownerID]), nil
}

func (m *MemoryRepository) Save(_ context.Context, ownerID string, c Consent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.consents[ownerID] = clone(c)
	return nil
}

func clone(c Consent) Consent {
	if c.UpdatedAt != nil {
		t := *c.UpdatedAt
		c.UpdatedAt = &t
	}
	return c
}
