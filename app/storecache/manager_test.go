package storecache_test

import (
	"testing"
	"time"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/stretchr/testify/require"

	"cosmossdk.io/log"
	"cosmossdk.io/store/cache"
	"cosmossdk.io/store/iavl"
	"cosmossdk.io/store/metrics"
	"cosmossdk.io/store/types"

	"stoc/app/storecache"
)

var (
	feeKey = []byte("fee_collector")
	oldFee = []byte("23625000000000")
	newFee = []byte("1")
)

// gatedStore parks one tree write until released, so a test can read in the middle of it.
type gatedStore struct {
	types.CommitKVStore
	armed            bool
	entered, release chan struct{}
}

func (g *gatedStore) park() {
	if g.armed {
		g.armed = false
		close(g.entered)
		<-g.release
	}
}

func (g *gatedStore) Delete(k []byte) { g.park(); g.CommitKVStore.Delete(k) }
func (g *gatedStore) Set(k, v []byte) { g.park(); g.CommitKVStore.Set(k, v) }

func newGated(t *testing.T) (*gatedStore, types.StoreKey) {
	t.Helper()
	key := types.NewKVStoreKey("bank")
	tree, err := iavl.LoadStore(dbm.NewMemDB(), log.NewNopLogger(), key, types.CommitID{}, 100, false, metrics.NewNoOpMetrics())
	require.NoError(t, err)
	return &gatedStore{CommitKVStore: tree.(types.CommitKVStore), entered: make(chan struct{}), release: make(chan struct{})}, key
}

// readDuring runs write and, while its tree operation is parked, a branched read like Simulate does.
func readDuring(g *gatedStore, store types.CommitKVStore, write func()) {
	g.armed = true
	wrote, read := make(chan struct{}), make(chan struct{})
	go func() { write(); close(wrote) }()
	<-g.entered
	go func() { store.CacheWrap().(types.KVStore).Get(feeKey); close(read) }()
	select {
	case <-read: // not serialized: the read finished inside the gap
	case <-time.After(200 * time.Millisecond):
	}
	close(g.release)
	<-wrote
	<-read
}

func TestDeleteIsAtomicWithConcurrentRead(t *testing.T) {
	g, key := newGated(t)
	store := storecache.NewManager(cache.DefaultCommitKVStoreCacheSize).GetStoreCache(key, g)
	store.Set(feeKey, oldFee)

	readDuring(g, store, func() { store.Delete(feeKey) })

	require.Nil(t, g.CommitKVStore.Get(feeKey))
	require.Nil(t, store.Get(feeKey), "cache resurrected a deleted value")
}

func TestSetIsAtomicWithConcurrentRead(t *testing.T) {
	g, key := newGated(t)
	store := storecache.NewManager(cache.DefaultCommitKVStoreCacheSize).GetStoreCache(key, g)
	g.CommitKVStore.Set(feeKey, oldFee) // in the tree only, so the first read misses

	readDuring(g, store, func() { store.Set(feeKey, newFee) })

	require.Equal(t, newFee, g.CommitKVStore.Get(feeKey))
	require.Equal(t, newFee, store.Get(feeKey))
}

// Documents why the package exists. When this fails the SDK is fixed and storecache can go.
func TestSDKCacheStillHasTheRace(t *testing.T) {
	g, key := newGated(t)
	store := cache.NewCommitKVStoreCacheManager(cache.DefaultCommitKVStoreCacheSize).GetStoreCache(key, g)
	store.Set(feeKey, oldFee)

	readDuring(g, store, func() { store.Delete(feeKey) })

	require.Nil(t, g.CommitKVStore.Get(feeKey))
	require.Equal(t, oldFee, store.Get(feeKey))
}

func TestManagerReusesUnwrapsAndResets(t *testing.T) {
	g, key := newGated(t)
	m := storecache.NewManager(cache.DefaultCommitKVStoreCacheSize)
	require.Nil(t, m.Unwrap(key))

	store := m.GetStoreCache(key, g)
	require.Same(t, store, m.GetStoreCache(key, g))
	require.Same(t, g, m.Unwrap(key))

	m.Reset()
	require.Nil(t, m.Unwrap(key))
	require.NotSame(t, store, m.GetStoreCache(key, g))
}
