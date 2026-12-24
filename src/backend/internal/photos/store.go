package photos

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/Ekosik7/Antheia/backend/internal/ids"
)

const (
	MaxPhotosPerOwner    = 3
	DefaultMaxTotalBytes = 256 << 20
)

var (
	ErrOwnerLimit  = errors.New("photos: owner photo limit reached")
	ErrStorageFull = errors.New("photos: storage is full")
)

type Photo struct {
	ID        string    `json:"id"`
	Format    string    `json:"format"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
	Data      []byte    `json:"-"`
}

type Repository interface {
	Create(ctx context.Context, ownerID string, p Photo) (Photo, error)
	Get(ctx context.Context, ownerID, photoID string) (Photo, bool, error)
	List(ctx context.Context, ownerID string) ([]Photo, error)
	Delete(ctx context.Context, ownerID, photoID string) (bool, error)
}

type MemoryRepository struct {
	mu         sync.RWMutex
	maxTotal   int64
	totalBytes int64
	photos     map[string]map[string]Photo
}

func NewMemoryRepository(maxTotalBytes int64) *MemoryRepository {
	return &MemoryRepository{maxTotal: maxTotalBytes, photos: make(map[string]map[string]Photo)}
}

func (m *MemoryRepository) Create(_ context.Context, ownerID string, p Photo) (Photo, error) {
	id, err := ids.New()
	if err != nil {
		return Photo{}, err
	}
	p = clone(p)
	p.ID = id
	p.Size = int64(len(p.Data))

	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.photos[ownerID]) >= MaxPhotosPerOwner {
		return Photo{}, ErrOwnerLimit
	}
	if m.totalBytes+p.Size > m.maxTotal {
		return Photo{}, ErrStorageFull
	}
	if m.photos[ownerID] == nil {
		m.photos[ownerID] = make(map[string]Photo)
	}
	m.photos[ownerID][id] = p
	m.totalBytes += p.Size
	return clone(p), nil
}

func (m *MemoryRepository) Get(_ context.Context, ownerID, photoID string) (Photo, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.photos[ownerID][photoID]
	if !ok {
		return Photo{}, false, nil
	}
	return clone(p), true, nil
}

func (m *MemoryRepository) List(_ context.Context, ownerID string) ([]Photo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]Photo, 0, len(m.photos[ownerID]))
	for _, p := range m.photos[ownerID] {
		p.Data = nil
		list = append(list, p)
	}
	sort.Slice(list, func(i, j int) bool {
		if !list[i].CreatedAt.Equal(list[j].CreatedAt) {
			return list[i].CreatedAt.Before(list[j].CreatedAt)
		}
		return list[i].ID < list[j].ID
	})
	return list, nil
}

func (m *MemoryRepository) Delete(_ context.Context, ownerID, photoID string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.photos[ownerID][photoID]
	if !ok {
		return false, nil
	}
	clear(p.Data)
	delete(m.photos[ownerID], photoID)
	if len(m.photos[ownerID]) == 0 {
		delete(m.photos, ownerID)
	}
	m.totalBytes -= p.Size
	return true, nil
}

func clone(p Photo) Photo {
	p.Data = append([]byte(nil), p.Data...)
	return p
}
