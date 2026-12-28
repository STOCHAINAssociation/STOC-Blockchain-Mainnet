package storecache_test

import (
	"encoding/binary"
	"sync"
	"sync/atomic"
	"testing"

	"cosmossdk.io/log"
	"cosmossdk.io/store/metrics"
	"cosmossdk.io/store/rootmulti"
	storetypes "cosmossdk.io/store/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/stretchr/testify/require"
)

// Queries read the latest committed version while the next block is being
// committed. With cosmos/iavl < v1.2.7 such a read could put a value back into
// the fast node cache after the commit had removed it, so later blocks on that
// node executed on a stale value (AppHash mismatch).
func TestQueryDuringCommitDoesNotLeaveStaleValue(t *testing.T) {
	const rounds, filler = 400, 300
	key := storetypes.NewKVStoreKey("bank")
	ms := rootmulti.NewStore(dbm.NewMemDB(), log.NewNopLogger(), metrics.NewNoOpMetrics())
	ms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, nil)
	require.NoError(t, ms.LoadLatestVersion())

	hot := []byte("\x00fee_collector")
	var version atomic.Int64
	var stop atomic.Bool
	var wg sync.WaitGroup
	defer func() { stop.Store(true); wg.Wait() }()

	stale := 0
	for i := uint64(1); i <= rounds; i++ {
		st := ms.GetCommitKVStore(key)
		st.Set(hot, binary.BigEndian.AppendUint64(nil, i))
		version.Store(ms.Commit().Version)
		if i == 1 {
			for r := 0; r < 4; r++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for !stop.Load() {
						if q, err := ms.CacheMultiStoreWithVersion(version.Load()); err == nil {
							q.GetKVStore(key).Get(hot)
						}
					}
				}()
			}
		}
		// next block empties the balance and touches other keys
		st.Delete(hot)
		for k := uint64(0); k < filler; k++ {
			st.Set(binary.BigEndian.AppendUint64([]byte("k"), k), binary.BigEndian.AppendUint64(nil, i))
		}
		version.Store(ms.Commit().Version)
		if st.Get(hot) != nil {
			stale++
		}
	}
	require.Zero(t, stale, "stale reads after delete+commit, out of %d", rounds)
}
