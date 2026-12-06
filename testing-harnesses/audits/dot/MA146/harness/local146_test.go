package main

import (
	"bytes"
	"cmp"
	"fmt"
	"runtime"
	"runtime/debug"
	"slices"
	"sync"
	"testing"
	"time"
)

func (s *Store) checkChunksLegacy146(tbl *digestTable, deep bool) []chunkFailure {
	n := tbl.len()
	order := make([]uint32, n)
	for i := range order {
		order[i] = uint32(i)
	}
	if deep && n > 1 {
		type pos struct {
			pack uint32
			off  uint64
		}
		where := make([]pos, n)
		st := s.packSnap()
		for i := range where {
			if loc, ok := st.lookup(tbl.keys[i]); ok {
				where[i] = pos{uint32(loc.pack) + 1, loc.off}
			}
		}
		slices.SortFunc(order, func(a, b uint32) int {
			return cmp.Or(cmp.Compare(where[a].pack, where[b].pack), cmp.Compare(where[a].off, where[b].off), cmp.Compare(a, b))
		})
	}
	var mu sync.Mutex
	var bad []chunkFailure
	block := 256
	if deep {
		block = 16
	}
	parallelForState(n, maintWorkers(), block, func() *packHandles { return &packHandles{} }, (*packHandles).close,
		func(h *packHandles, k int) {
			i := order[k]
			if kind, detail := s.checkChunk(tbl.keys[i], tbl.lens[i], deep, h); kind != "" {
				mu.Lock()
				bad = append(bad, chunkFailure{i, kind, detail})
				mu.Unlock()
			}
		})
	slices.SortFunc(bad, func(a, b chunkFailure) int { return cmp.Compare(a.idx, b.idx) })
	return bad
}

func TestMA146LocalControl(t *testing.T) {
	for _, mode := range []string{"small-segment", "local-pack"} {
		var s *Store
		var e error
		if mode == "local-pack" {
			dir, _ := df22Store(t, 12, 1200000)
			s, e = OpenStore(dir)
		} else {
			s, e = OpenStore(t.TempDir())
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := 0; i < 96; i++ {
				data := bytes.Repeat([]byte{byte(i + 1)}, 32<<10)
				_, e := s.PutObject("b", fmt.Sprint(i), data, "application/octet-stream", nil)
				mustOK(t, e)
			}
		}
		mustOK(t, e)
		r, e := s.reachabilityScanOpts(reachOpts{})
		mustOK(t, e)
		if s.hasRemoteBodies() || len(r.invalidChunks) != 0 || r.tbl.len() < 70 {
			t.Fatal("wrong local control fixture")
		}
		for _, g := range []int{73, -1} {
			old := debug.SetGCPercent(g)
			for i := 0; i < 14; i++ {
				for j := 0; j < 2; j++ {
					candidate := (i+j)%2 != 0
					check := s.checkChunksLegacy146
					if candidate {
						check = s.checkChunksParallel
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					result := check(r.tbl, true)
					us := time.Since(t0).Microseconds()
					runtime.ReadMemStats(&b)
					if len(result) != 0 {
						t.Fatal("legal local records failed", result)
					}
					fmt.Printf("LOCAL146\t%s\t%d\t%d\t%t\t%d\t%d\t%d\n", mode, g, i, candidate, r.tbl.len(), b.TotalAlloc-a.TotalAlloc, us)
				}
			}
			debug.SetGCPercent(old)
		}
		mustOK(t, s.Close())
	}
}
