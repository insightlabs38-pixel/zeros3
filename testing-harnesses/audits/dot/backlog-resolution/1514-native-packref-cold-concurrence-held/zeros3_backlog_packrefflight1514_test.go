package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogNativePackRefFlight1514(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	objs := df194Collection(11, 180)
	for i := 0; i < len(objs); i++ {
		name := fmt.Sprintf("schemas/%03d.yaml", i)
		if _, e = s.PutObject("b", name, objs[name], "", nil); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	opt := defaultCompactOptions()
	opt.MinBytes = 1
	if _, e = compactStore(dir, opt); e != nil {
		t.Fatal(e)
	}
	if _, e = repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true}); e != nil {
		t.Fatal(e)
	}
	if _, e = gcCollect(dir, true); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	st := s.packSnap()
	type row struct {
		h [32]byte
		l packLoc
		b []byte
	}
	var rows []row
	for sum, loc := range st.primaries() {
		if loc.codec != packCodecRel2 {
			continue
		}
		dict, e := st.dictFor(loc.pack)(packRefKey)
		if e != nil {
			t.Fatal(e)
		}
		if dict.ref == nil || !dict.ref.anchored() {
			continue
		}
		b, e := s.readPacked(*sum, loc)
		if e != nil || sha256.Sum256(b) != *sum {
			t.Fatal("native verified record", e)
		}
		rows = append(rows, row{*sum, loc, bytes.Clone(b)})
		if len(rows) >= 8 {
			break
		}
	}
	if len(rows) < 2 {
		t.Fatal("no actual anchored records", len(rows))
	}
	// Keep one actual record for same-key simultaneous cold readers; another from same pack is useful mixed control.
	same := rows[0]
	var mixed []row
	for _, r := range rows {
		if r.l.pack == same.l.pack {
			mixed = append(mixed, r)
		}
	}
	if len(mixed) < 2 {
		t.Fatal("need actual same-pack records")
	}
	var opens, anchors atomic.Int64
	testHook = func(p string) {
		switch p {
		case "ref1514-open-ref":
			opens.Add(1)
		case "ref1514-anchor-load":
			anchors.Add(1)
		}
	}
	defer func() { testHook = nil }()
	reset := func() {
		packDicts.Lock()
		clear(packDicts.m)
		packDicts.order = nil
		packDicts.Unlock()
		refPageCache.mu.Lock()
		clear(refPageCache.m)
		refPageCache.lru.Init()
		refPageCache.n = 0
		refPageCache.mu.Unlock()
	}
	for _, workers := range []int{1, 8, 32, 64} {
		for _, mix := range []bool{false, true} {
			for rep := 0; rep < 4; rep++ {
				reset()
				opens.Store(0)
				anchors.Store(0)
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := make(chan struct{})
				times := make([]time.Duration, workers)
				var wg sync.WaitGroup
				for i := 0; i < workers; i++ {
					wg.Add(1)
					go func(i int) {
						defer wg.Done()
						<-start
						r := same
						if mix {
							r = mixed[i%len(mixed)]
						}
						now := time.Now()
						b, e := s.readPacked(r.h, r.l)
						times[i] = time.Since(now)
						if e != nil || !bytes.Equal(b, r.b) {
							t.Errorf("exact native cold reads %d: %v", i, e)
						}
					}(i)
				}
				now := time.Now()
				close(start)
				wg.Wait()
				wall := time.Since(now)
				runtime.ReadMemStats(&m1)
				slices.Sort(times)
				t.Logf("ref1514 workers=%d mixed=%t rep=%d opens=%d anchor_loads=%d wall_us=%d p95_us=%d alloc=%d", workers, mix, rep, opens.Load(), anchors.Load(), wall.Microseconds(), times[(workers-1)*95/100].Microseconds(), m1.TotalAlloc-m0.TotalAlloc)
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep exact", e, v.Issues)
	}
}
