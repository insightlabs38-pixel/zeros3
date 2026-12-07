// An owned-fixture comparison, not a change to Store.checkChunksParallel.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func ma604Shallow(s *Store, tab *digestTable, batch bool, afterLookup func(int)) []chunkFailure {
	// Ordinary comparison uses the same worker group geometry as batching
	// so this experiment only prices the locator batch, not scheduling.
	var lock sync.Mutex
	var bad []chunkFailure
	record := func(k int) {
		kind, detail := s.checkChunk(tab.keys[k], tab.lens[k], false, nil)
		if kind != "" {
			lock.Lock()
			bad = append(bad, chunkFailure{uint32(k), kind, detail})
			lock.Unlock()
		}
	}
	n := tab.len()
	parallelFor((n+locBatch-1)/locBatch, maintWorkers(), 256/locBatch, func(g int) {
		lo := g * locBatch
		hi := min(n, lo+locBatch)
		if !batch || testHook != nil {
			for i := lo; i < hi; i++ {
				record(i)
			}
			return
		}
		st := s.packSnap()
		var got [locBatch]*locRec
		st.bestMany(tab.keys[lo:hi], got[:hi-lo])
		if afterLookup != nil {
			afterLookup(g)
		}
		for j := lo; j < hi; j++ {
			if r := got[j-lo]; r != nil && int64(r.logical()) == tab.lens[j] && s.packSnap() == st {
				// Exact key was found by the original same-snapshot batch.
				// The proof has the same shallow linearization point as packLookup.
				continue
			}
			record(j)
		}
	})
	slices.SortFunc(bad, func(x, y chunkFailure) int {
		if x.idx < y.idx {
			return -1
		}
		if x.idx > y.idx {
			return 1
		}
		return 0
	})
	return bad
}

func TestMA604NativeBatchLookup(t *testing.T) {
	for _, cfg := range []struct {
		n, packs int
		mixed    bool
	}{{256, 1, false}, {16384, 1, false}, {65536, 32, false}, {4096, 16, true}} {
		t.Run(fmt.Sprintf("%d-%d-%t", cfg.n, cfg.packs, cfg.mixed), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			tab := newDigestTable(cfg.n)
			makeValue := func(i int) []byte { b := make([]byte, 64); binary.LittleEndian.PutUint64(b, uint64(i)); return b }
			for p := 0; p < cfg.packs; p++ {
				lo, hi := p*cfg.n/cfg.packs, (p+1)*cfg.n/cfg.packs
				broken := make([][]byte, 0, hi-lo)
				for i := lo; i < hi; i++ {
					b := makeValue(i)
					sum := sha256.Sum256(b)
					tab.put(sum, int64(len(b)))
					if cfg.mixed && i%4 == 0 {
						path := s.chunkPath(sum)
						mustOK(t, os.MkdirAll(filepath.Dir(path), 0755))
						mustOK(t, os.WriteFile(path, b, 0644))
					} else {
						broken = append(broken, b)
					}
				}
				fb07AddRawPack(t, s, broken...)
			}
			if len(s.checkChunksParallel(tab, false)) != 0 {
				t.Fatal("truth did not find all the real pack/loose records")
			}
			if v := ma604Shallow(s, tab, true, nil); len(v) != 0 {
				t.Fatal("batch healthy parity")
			}
			t.Logf("MA604 shape=%d/%d/mixed=%t locatorLevels=%d", cfg.n, cfg.packs, cfg.mixed, len(s.packSnap().levels))
			modes := []string{"scalar", "batch", "alias"}
			if os.Getenv("MA604_REVERSE") == "1" {
				slices.Reverse(modes)
			}
			for _, mode := range modes {
				for cycle := range 6 {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					p, w := ma483CPU(t), time.Now()
					const reps = 16
					for range reps {
						if bad := ma604Shallow(s, tab, mode == "batch", nil); len(bad) != 0 {
							t.Fatal("exact shallow proof failed")
						}
					}
					cpu, wall := ma483CPU(t)-p, time.Since(w)
					runtime.ReadMemStats(&b)
					t.Logf("MA604 mode=%s n=%d packs=%d mixed=%t cycle=%d cpuNS=%d wallNS=%d allocB=%d allocs=%d", mode, cfg.n, cfg.packs, cfg.mixed, cycle, cpu.Nanoseconds()/reps, wall.Nanoseconds()/reps, (b.TotalAlloc-a.TotalAlloc)/reps, (b.Mallocs-a.Mallocs)/reps)
				}
			}
			bad := newDigestTable(2)
			bad.put(sha256.Sum256(makeValue(1)), 64)
			bad.put(sha256.Sum256([]byte("missing reference")), 9)
			if have, want := ma604Shallow(s, bad, true, nil), s.checkChunksParallel(bad, false); !slices.Equal(have, want) {
				t.Fatal("ordered real absent fallback differed")
			}
		})
	}
}
func TestMA604ChangedSnapshotFallback(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	raw := []byte(strings.Repeat("native-owned fixture", 16))
	p, _ := fb07AddRawPack(t, s, raw)
	tab := newDigestTable(1)
	tab.put(sha256.Sum256(raw), int64(len(raw)))
	got := ma604Shallow(s, tab, true, func(_ int) {
		s.packMu.Lock()
		defer s.packMu.Unlock()
		st := s.packSnap()
		for i, x := range st.packs {
			if x.id == p.id && x.tier == p.tier {
				s.packSt.Store(st.withoutPacks([]int32{int32(i)}))
				return
			}
		}
		t.Fatal("original healthy fixture pack missing")
	})
	if want := s.checkChunksParallel(tab, false); len(want) != 1 || !slices.Equal(want, got) {
		t.Fatalf("obsolete state did not use exact fallback: %v vs %v", got, want)
	}
}
