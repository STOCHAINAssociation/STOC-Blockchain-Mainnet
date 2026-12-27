// Package storecache provides the inter-block cache used by the app.
package storecache

import (
	"sync"

	"cosmossdk.io/store/cache"
	"cosmossdk.io/store/cachekv"
	"cosmossdk.io/store/types"
)

var (
	_ types.MultiStorePersistentCache = (*Manager)(nil)
	_ types.CommitKVStore             = (*lockedStore)(nil)
)

// Manager hands out the SDK inter-block caches.
type Manager struct {
	inner  *cache.CommitKVStoreCacheManager
	stores map[string]*lockedStore
}

// NewManager returns a Manager whose caches hold up to size entries per store.
func NewManager(size uint) *Manager {
	return &Manager{
		inner:  cache.NewCommitKVStoreCacheManager(size),
		stores: make(map[string]*lockedStore),
	}
}

// GetStoreCache returns the cache of the store identified by key, creating it on first use.
func (m *Manager) GetStoreCache(key types.StoreKey, store types.CommitKVStore) types.CommitKVStore {
	if s, ok := m.stores[key.Name()]; ok {
		return s
	}
	s := &lockedStore{CommitKVStore: m.inner.GetStoreCache(key, store)}
	m.stores[key.Name()] = s
	return s
}

// Unwrap returns the store below the cache, or nil when the key has no cache.
func (m *Manager) Unwrap(key types.StoreKey) types.CommitKVStore {
	return m.inner.Unwrap(key)
}

// Reset drops all caches.
func (m *Manager) Reset() {
	m.inner.Reset()
	clear(m.stores)
}

// lockedStore wraps the SDK cache of one store.
type lockedStore struct {
	types.CommitKVStore // the SDK cache
	mtx                 sync.Mutex
}

func (s *lockedStore) Get(key []byte) []byte {
	s.mtx.Lock()
	defer s.mtx.Unlock()
	return s.CommitKVStore.Get(key)
}

func (s *lockedStore) Set(key, value []byte) {
	s.mtx.Lock()
	defer s.mtx.Unlock()
	s.CommitKVStore.Set(key, value)
}

func (s *lockedStore) Delete(key []byte) {
	s.mtx.Lock()
	defer s.mtx.Unlock()
	s.CommitKVStore.Delete(key)
}

// CacheWrap branches over the wrapped store.
func (s *lockedStore) CacheWrap() types.CacheWrap {
	return cachekv.NewStore(s)
}
