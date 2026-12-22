package closet

import (
	"context"
	"errors"
	"sort"
	"sync"

	"github.com/Ekosik7/Antheia/backend/internal/ids"
)

const MaxItemsPerOwner = 200

var ErrLimitReached = errors.New("closet: item limit reached")

type Repository interface {
	List(ctx context.Context, ownerID string) ([]Item, error)
	Create(ctx context.Context, ownerID string, it Item) (Item, error)
	Get(ctx context.Context, ownerID, itemID string) (Item, bool, error)
	Update(ctx context.Context, ownerID string, it Item) (bool, error)
	Delete(ctx context.Context, ownerID, itemID string) (bool, error)
}

type entry struct {
	item Item
	seq  int
}

type MemoryRepository struct {
	mu    sync.RWMutex
	seq   int
	items map[string]map[string]entry
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{items: make(map[string]map[string]entry)}
}

func (m *MemoryRepository) List(_ context.Context, ownerID string) ([]Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	owned := m.items[ownerID]
	entries := make([]entry, 0, len(owned))
	for _, e := range owned {
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].seq < entries[j].seq })
	out := make([]Item, 0, len(entries))
	for _, e := range entries {
		out = append(out, clone(e.item))
	}
	return out, nil
}

func (m *MemoryRepository) Create(_ context.Context, ownerID string, it Item) (Item, error) {
	id, err := ids.New()
	if err != nil {
		return Item{}, err
	}
	it = clone(it)
	it.ID = id

	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.items[ownerID]) >= MaxItemsPerOwner {
		return Item{}, ErrLimitReached
	}
	if m.items[ownerID] == nil {
		m.items[ownerID] = make(map[string]entry)
	}
	m.seq++
	m.items[ownerID][id] = entry{item: it, seq: m.seq}
	return clone(it), nil
}

func (m *MemoryRepository) Get(_ context.Context, ownerID, itemID string) (Item, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	e, ok := m.items[ownerID][itemID]
	if !ok {
		return Item{}, false, nil
	}
	return clone(e.item), true, nil
}

func (m *MemoryRepository) Update(_ context.Context, ownerID string, it Item) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.items[ownerID][it.ID]
	if !ok {
		return false, nil
	}
	e.item = clone(it)
	m.items[ownerID][it.ID] = e
	return true, nil
}

func (m *MemoryRepository) Delete(_ context.Context, ownerID, itemID string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.items[ownerID][itemID]; !ok {
		return false, nil
	}
	delete(m.items[ownerID], itemID)
	return true, nil
}

func clone(it Item) Item {
	it.Colors = append([]string(nil), it.Colors...)
	return it
}
