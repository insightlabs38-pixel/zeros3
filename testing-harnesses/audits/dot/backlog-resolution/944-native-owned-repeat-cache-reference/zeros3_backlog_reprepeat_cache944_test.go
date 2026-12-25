package main

import (
	"fmt"
	"sort"
)

type repeatEntry944 struct {
	id [32]byte
	b  []byte
}
type repeatRead944 struct {
	src                               *storeRepSource
	root                              [32]byte
	d                                 *repDesc
	offs                              []int64
	cap, charge                       int
	maxEntries                        int
	borrowed                          int
	policy                            int
	lastEnd                           int64
	seen                              map[[32]byte]bool
	ring                              [128][32]byte
	at, used                          int
	lru                               []repeatEntry944
	hits, admissions, evictions, peak int
}

func (r *repeatRead944) read(p []byte, off int64) (int, error) {
	end := off + int64(len(p))
	seq := off == r.lastEnd
	r.lastEnd = end
	fallback := func() (int, error) { return r.src.ReadAt(r.root, p, off) }
	if r.policy == 0 || seq || len(p) == 0 || off < 0 || end > r.d.Size {
		return fallback()
	}
	first := sort.Search(len(r.d.Refs), func(i int) bool { return r.offs[i+1] > off })
	if first >= len(r.d.Refs) || end > r.offs[first+1] {
		return fallback()
	}
	ref := r.d.Refs[first]
	from := off - r.offs[first]
	for i, e := range r.lru {
		if e.id == ref.SHA {
			if len(e.b) != int(ref.Len) {
				return 0, fmt.Errorf("repeat descriptor length")
			}
			r.hits++
			copy(r.lru[1:i+1], r.lru[:i])
			r.lru[0] = e
			return copy(p, e.b[from:]), nil
		}
	}
	if r.policy > 0 && !r.seen[ref.SHA] {
		if r.seen == nil {
			r.seen = make(map[[32]byte]bool)
		}
		if r.used == len(r.ring) {
			delete(r.seen, r.ring[r.at])
		} else {
			r.used++
		}
		r.ring[r.at] = ref.SHA
		r.at = (r.at + 1) % len(r.ring)
		r.seen[ref.SHA] = true
		return fallback()
	}
	if int(ref.Len) > r.cap {
		return fallback()
	}
	// Actual native chunk method verifies packed/loose bytes and exactly checks the descriptor length.
	// Scope is one trusted source in this test reference, never a cross-request cache.
	r.src.mu.Lock()
	before := r.src.stats.StoredBytes
	cached := r.src.pre[ref.SHA]
	b, e := r.src.chunk(ref.SHA, int64(ref.Len))
	if e != nil {
		r.src.mu.Unlock()
		return 0, e
	}
	var private []byte
	// Test-only: a newly fetched packed record is an independent allocation
	// in owner DF171. Prefetched records are already copied and immutable.
	// Never borrow staged, fallback, previously unknown lastD, or remote bytes.
	owned := r.src.stats.StoredBytes > before || (len(cached) == len(b) && len(b) > 0 && &cached[0] == &b[0])
	if r.policy >= 2 && owned && len(r.src.mem) == 0 && r.src.missing == nil && !r.src.s.hasRemoteBodies() {
		private = b
		r.borrowed++
	} else {
		private = append([]byte(nil), b...)
	}
	r.src.mu.Unlock()
	charge := cap(private)
	if charge > r.cap {
		return copy(p, private[from:]), nil
	}
	for len(r.lru) > 0 && (r.charge+charge > r.cap || len(r.lru) >= r.maxEntries) {
		j := len(r.lru) - 1
		r.charge -= cap(r.lru[j].b)
		r.lru[j] = repeatEntry944{}
		r.lru = r.lru[:j]
		r.evictions++
	}
	r.lru = append(r.lru, repeatEntry944{})
	copy(r.lru[1:], r.lru[:len(r.lru)-1])
	r.lru[0] = repeatEntry944{ref.SHA, private}
	r.charge += charge
	r.peak = max(r.peak, r.charge)
	r.admissions++
	return copy(p, private[from:]), nil
}
