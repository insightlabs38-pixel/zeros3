package main
import("sync";"sync/atomic";"time")
type clockShard[V any] struct {
	mu    sync.RWMutex
	m     map[[32]byte]*clockEntry[V]
	ring  []*clockEntry[V]
	hand  int
	bytes int64
	cap   int64
	gen   uint64 // bumped by purge: inserts prepared before it are refused
}

type clockEntry[V any] struct {
	key  [32]byte
	val  V
	cost int64
	born int64 // cacheNow() at insertion: when this entry was last verified against storage
	ref  atomic.Bool
	slot int
}

// cacheRevalidateAfter bounds how long a cached manifest or chunk is served
// without being read back from storage: an entry older than this is treated as a
// miss, so the read that replaces it re-reads and re-verifies the real bytes
// (and a failure evicts it). Damage to a hot manifest or chunk therefore becomes
// visible to GET/HEAD/range reads within this interval even if nothing else
// (verify, restart, eviction) has looked at it. Zero or negative disables
// expiry. A var for tests.
var cacheRevalidateAfter = 30 * time.Second

var cacheClockStart = time.Now()

func cacheNow() int64 { return int64(time.Since(cacheClockStart)) }

func (e *clockEntry[V]) expired() bool {
	return cacheRevalidateAfter > 0 && cacheNow()-e.born > int64(cacheRevalidateAfter)
}

func (sh *clockShard[V]) init(cap int64) {
	sh.m, sh.cap = map[[32]byte]*clockEntry[V]{}, cap
}

// getLocked returns the entry for key, marking it used; the caller holds mu (read or write).
func (sh *clockShard[V]) getLocked(key [32]byte) *clockEntry[V] {
	e := sh.m[key]
	if e != nil && !e.ref.Load() {
		e.ref.Store(true)
	}
	return e
}

// insertLocked adds val unless gen is stale (a purge intervened) or cost is
// larger than the shard; it reports evictions and whether val was stored.
func (sh *clockShard[V]) insertLocked(key [32]byte, val V, cost int64, gen uint64) (evicted int64, stored, stale, oversize bool) {
	switch {
	case gen != sh.gen:
		return 0, false, true, false
	case cost > sh.cap:
		return 0, false, false, true
	}
	if old := sh.m[key]; old != nil {
		sh.removeLocked(old)
	}
	for sh.bytes+cost > sh.cap && len(sh.ring) > 0 {
		if sh.hand >= len(sh.ring) {
			sh.hand = 0
		}
		e := sh.ring[sh.hand]
		if e.ref.Swap(false) {
			sh.hand++
			continue
		}
		sh.removeLocked(e)
		evicted++
	}
	e := &clockEntry[V]{key: key, val: val, cost: cost, born: cacheNow(), slot: len(sh.ring)}
	sh.ring = append(sh.ring, e)
	sh.m[key] = e
	sh.bytes += cost
	return evicted, true, false, false
}

func (sh *clockShard[V]) removeLocked(e *clockEntry[V]) {
	last := len(sh.ring) - 1
	sh.ring[e.slot] = sh.ring[last]
	sh.ring[e.slot].slot = e.slot
	sh.ring[last] = nil
	sh.ring = sh.ring[:last]
	delete(sh.m, e.key)
	sh.bytes -= e.cost
}

func (sh *clockShard[V]) purgeLocked() {
	sh.m, sh.ring, sh.hand, sh.bytes = map[[32]byte]*clockEntry[V]{}, nil, 0, 0
	sh.gen++
}

