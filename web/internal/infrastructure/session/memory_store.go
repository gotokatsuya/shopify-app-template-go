package session

import (
	"context"
	"fmt"
	"sync"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/domain"
)

// MemoryStore is a simple in-memory implementation of Store.
type MemoryStore struct {
	mu     sync.RWMutex
	byID   map[string]*domain.Session
	byShop map[string]*domain.Session
}

// Ensure MemoryStore implements Store.
var _ Store = (*MemoryStore)(nil)

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return newMemoryStoreWithMaps(make(map[string]*domain.Session), make(map[string]*domain.Session))
}

func newMemoryStoreWithMaps(byID map[string]*domain.Session, byShop map[string]*domain.Session) *MemoryStore {
	return &MemoryStore{
		byID:   byID,
		byShop: byShop,
	}
}

// GetByID returns a session by its ID.
func (m *MemoryStore) GetByID(ctx context.Context, id string) (*domain.Session, error) {
	_ = ctx // TODO: use context if needed.
	m.mu.RLock()
	defer m.mu.RUnlock()
	if s, ok := m.byID[id]; ok {
		fmt.Printf("MemoryStore:GetByID id:%v\n", s.ID)
		return s, nil
	}
	return nil, ErrNotFound
}

// GetByShop returns a session by shop domain.
func (m *MemoryStore) GetByShop(ctx context.Context, shop string) (*domain.Session, error) {
	_ = ctx // TODO: use context if needed.
	m.mu.RLock()
	defer m.mu.RUnlock()
	if s, ok := m.byShop[shop]; ok {
		fmt.Printf("MemoryStore:GetByShop id:%v\n", s.ID)
		return s, nil
	}
	return nil, ErrNotFound
}

// Save persists the session in memory.
func (m *MemoryStore) Save(ctx context.Context, s *domain.Session) error {
	_ = ctx // TODO: use context if needed.
	if s == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byID[s.ID] = s
	m.byShop[s.Shop] = s
	fmt.Printf("MemoryStore:Save id:%v\n", s.ID)
	return nil
}

// DeleteByID removes a session by its ID.
func (m *MemoryStore) DeleteByID(ctx context.Context, id string) error {
	_ = ctx // TODO: use context if needed.
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.byID[id]; ok {
		delete(m.byShop, s.Shop)
	}
	delete(m.byID, id)
	fmt.Printf("MemoryStore:DeleteByID id:%v\n", id)
	return nil
}

// DeleteByShop removes sessions for a shop.
func (m *MemoryStore) DeleteByShop(ctx context.Context, shop string) error {
	_ = ctx // TODO: use context if needed.
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.byShop[shop]; ok {
		delete(m.byID, s.ID)
	}
	delete(m.byShop, shop)
	fmt.Printf("MemoryStore:DeleteByShop shop:%v\n", shop)
	return nil
}
