package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

var locTreePrototype2743 bool
var locTreeMerges2743 atomic.Int64

func TestBacklogNativeTailPrototype2743(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	var packs []packInfo
	var rows [][]packEntry
	ts := []tier{tierCold, tierCold, tierWarm, tierHot}
	queries := map[[32]byte]bool{}
	for k, tierNow := range ts {
		b, e := s.newPackBuilder(tierNow, nil, 4096)
		must(e)
		seen := map[[32]byte]bool{}
		for i := 0; i < 4096; i++ {
			off := (i + k*1024) * 512
			v := src[off : off+512]
			sum := sha256.Sum256(v)
			if seen[sum] {
				continue
			}
			seen[sum] = true
			queries[sum] = true
			b.addEncoded(sum, len(v), v, packCodecRaw)
		}
		path, ent, e := b.Finish()
		must(e)
		_, verified, e := verifyPackFile(path)
		must(e)
		if !slices.Equal(ent, verified) {
			t.Fatal("actual physical index")
		}
		info, e := s.publishPack(tierNow, path, ent)
		must(e)
		packs = append(packs, info)
		rows = append(rows, ent)
	}
	s.locMergeWait()
	for i := 0; i < 1024; i++ {
		queries[sha256.Sum256([]byte(fmt.Sprint(i)))] = true
	}
	for _, batch := range []int{1, 16, 64} {
		for rep := 0; rep < 3; rep++ {
			var states, old [2]*packState
			for j := 0; j < 2; j++ {
				arm := (j + rep) % 2
				locTreePrototype2743 = arm == 1
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				st := &packState{packs: packs}
				before := locSyncRecordsIn.Load()
				trees := locTreeMerges2743.Load()
				for phase := 0; phase < 8; phase++ {
					for k, ent := range rows {
						lo, hi := len(ent)*phase/8, len(ent)*(phase+1)/8
						for i := lo; i < hi; i += batch {
							st, e = st.withRecords(uint32(k), ts[k], ent[i:min(i+batch, hi)], nil)
							must(e)
						}
					}
					if phase == 3 {
						old[arm] = st
					}
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				states[arm] = st
				if arm == 1 && locTreeMerges2743.Load() == trees {
					t.Fatal("native prototype not selected")
				}
				t.Logf("actual physical rows batch=%d rep=%d arm=%d publication=%s alloc=%d copied=%d tree merges=%d", batch, rep, arm, wall, b.TotalAlloc-a.TotalAlloc, locSyncRecordsIn.Load()-before, locTreeMerges2743.Load()-trees)
			}
			locTreePrototype2743 = false
			for _, pair := range [][2]*packState{old, states} {
				if len(pair[0].levels) != len(pair[1].levels) {
					t.Fatal("exact level count")
				}
				for i, ix := range pair[0].levels {
					if ix.size() != pair[1].levels[i].size() {
						t.Fatal("exact level row count")
					}
				}
				for _, mask := range []uint64{0, 1, 2, 3, 4, 8, 12, 15} {
					var gone []int32
					for i := range packs {
						if mask&(1<<i) != 0 {
							gone = append(gone, int32(i))
						}
					}
					a, b := pair[0].withoutPacks(gone), pair[1].withoutPacks(gone)
					for id := range queries {
						x, xo := a.lookup(id)
						y, yo := b.lookup(id)
						if xo != yo || xo && x != y {
							t.Fatal("exact primary", mask)
						}
						if !slices.Equal(a.appendLocs(nil, id), b.appendLocs(nil, id)) {
							t.Fatal("exact fallback", mask)
						}
					}
					// Retirement merge uses incumbent flat fallback; old snapshots untouched.
					aa, bb := a.settled(), b.settled()
					for id := range queries {
						if !slices.Equal(aa.appendLocs(nil, id), bb.appendLocs(nil, id)) {
							t.Fatal("exact settled fallback")
						}
					}
				}
			}
			ids := make([][32]byte, 0, len(queries))
			for id := range queries {
				ids = append(ids, id)
			}
			for j := 0; j < 2; j++ {
				arm := (j + rep) % 2
				at := time.Now()
				var got []*locRec
				got = make([]*locRec, len(ids))
				for z := 0; z < 4; z++ {
					states[arm].bestMany(ids, got)
				}
				count := 0
				for i, r := range got {
					want, ok := states[arm].lookup(ids[i])
					if r != nil {
						count++
						if !ok || r.loc() != want {
							t.Fatal("exact batched primary")
						}
					} else if ok {
						t.Fatal("missing batch")
					}
				}
				t.Logf("actual batch=%d rep=%d arm=%d mixed batched lookup=%s hits=%d", batch, rep, arm, time.Since(at), count)
			}
		}
	}
	locTreePrototype2743 = false
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
func TestBacklogNativeTailStore2743(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	for _, arm := range []bool{false, true} {
		locTreePrototype2743 = arm
		root := t.TempDir()
		s, e := OpenStore(root)
		must(e)
		must(s.CreateBucket("fixture"))
		before := locTreeMerges2743.Load()
		at := time.Now()
		for i := 0; i < 4096; i++ {
			_, e = s.PutObject("fixture", fmt.Sprintf("source/%04d", i), src[i*512:(i+1)*512], "", nil)
			must(e)
		}
		t.Logf("actual native Store prototype=%v puts=4096 elapsed=%s tree merges=%d", arm, time.Since(at), locTreeMerges2743.Load()-before)
		if arm && locTreeMerges2743.Load() == before {
			t.Fatal("actual Store prototype not exercised")
		}
		verify := func(q *Store) {
			for i := 0; i < 4096; i++ {
				_, got, e := q.GetObject("fixture", fmt.Sprintf("source/%04d", i))
				must(e)
				if !bytes.Equal(got, src[i*512:(i+1)*512]) {
					t.Fatal("native exact body")
				}
			}
			v, e := q.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		}
		verify(s)
		s.sealSegments()
		must(s.Close())
		locTreePrototype2743 = false
		q, e := OpenStore(root)
		must(e)
		verify(q)
		must(q.Close())
	}
}
