package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var activeLoc636 atomic.Bool
var captureMu636 sync.Mutex
var capturedLoc636 []*locIndex

func captureLoc636(ix *locIndex) {
	if activeLoc636.Load() {
		captureMu636.Lock()
		capturedLoc636 = append(capturedLoc636, ix)
		captureMu636.Unlock()
	}
}
func boundOnly636(levels []*locIndex, clash func(*locRec, *locRec), copied *int64) []*locIndex {
	for len(levels) > locMaxLevels {
		at := 0
		for i := 1; i+1 < len(levels); i++ {
			if levels[i].size()+levels[i+1].size() < levels[at].size()+levels[at+1].size() {
				at = i
			}
		}
		*copied += int64(levels[at].size() + levels[at+1].size())
		m := mergeLevels(levels[at:at+2], nil, true, clash)
		levels = slices.Concat(levels[:at], locNonEmpty(m), levels[at+2:])
	}
	return levels
}
func TestBacklogLocatorSettle636(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_636_TS"), "3.9.10.tgz"))
	if e != nil {
		t.Fatal(e)
	}
	old := locMaxLevels
	locMaxLevels = 4
	defer func() { locMaxLevels = old }()
	for _, profile := range []struct{ size, clients, each int }{{1024, 16, 256}, {64 << 10, 8, 128}} {
		t.Run(fmt.Sprint(profile.size), func(t *testing.T) {
			capturedLoc636 = nil
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			activeLoc636.Store(true)
			begin := locSyncRecordsIn.Load()
			var wg sync.WaitGroup
			errs := make([]error, profile.clients*profile.each)
			want := make([][]byte, len(errs))
			for lane := 0; lane < profile.clients; lane++ {
				wg.Add(1)
				go func(lane int) {
					defer wg.Done()
					for i := 0; i < profile.each; i++ {
						k := lane*profile.each + i
						off := k * 7919 % (len(raw) - profile.size)
						b := raw[off : off+profile.size]
						want[k] = b
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
						if e == nil {
							_, e = s.commitIngested("b", fmt.Sprintf("r/%06d", k), ing, "application/octet-stream", nil, putCondition{})
						}
						done()
						errs[k] = e
					}
				}(lane)
			}
			wg.Wait()
			s.sealSegments()
			activeLoc636.Store(false)
			nativeCopies := locSyncRecordsIn.Load() - begin
			for k, e := range errs {
				if e != nil {
					t.Fatal("actual native publication", e)
				}
				o441Check(t, s, fmt.Sprintf("r/%06d", k), want[k])
			}
			o441Deep(t, s)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			var sizes []int
			var inputs int64
			for _, x := range capturedLoc636 {
				sizes = append(sizes, x.size())
				inputs += int64(x.size())
			}
			if len(sizes) < 8 {
				t.Fatal("native batch trace too short", len(sizes))
			}
			slices.Sort(sizes)
			t.Logf("actual native publications size=%d clients=%d requests=%d batch_count=%d batch_p50=%d batch_p95=%d records=%d actual_sync_copy=%d exact_source_deep=true", profile.size, profile.clients, len(errs), len(sizes), sizes[len(sizes)/2], sizes[len(sizes)*95/100], inputs, nativeCopies)
			// No background/frozen/retired state in this replay. The input indexes are
			// the real immutable publications already collected; merge proofs use owner routine.
			var stock, alt []*locIndex
			var alternativeCopied int64
			var lookupKeys [][32]byte
			var levelStock, levelAlt int
			gold := map[[32]byte]locRec{}
			clash := func(a, b *locRec) { t.Fatal("unexpected contradictory native locator records") }
			begin = locSyncRecordsIn.Load()
			start := time.Now()
			for i, ix := range capturedLoc636 {
				stock = locSettle(append(stock, ix), nil, nil, clash)
				for _, r := range ix.recs {
					if old, ok := gold[r.sum]; !ok || cmpLocRec(&r, &old) < 0 {
						gold[r.sum] = r
					}
					lookupKeys = append(lookupKeys, r.sum)
				}
				if len(stock) > locMaxLevels {
					t.Fatal("native reference bound")
				}
				levelStock += len(stock)
				if i%127 == 0 {
					st := &packState{levels: stock}
					for _, sum := range lookupKeys[max(0, len(lookupKeys)-64):] {
						r := st.best(&sum)
						if r == nil || r.sum != sum {
							t.Fatal("native actual inserted reference")
						}
					}
				}
			}
			stockWall := time.Since(start)
			stockCopied := locSyncRecordsIn.Load() - begin
			start = time.Now()
			for _, ix := range capturedLoc636 {
				alt = boundOnly636(append(alt, ix), clash, &alternativeCopied)
				if len(alt) > locMaxLevels {
					t.Fatal("alternative reference bound")
				}
				levelAlt += len(alt)
			}
			altWall := time.Since(start)
			x, y := mergeLevels(stock, nil, true, clash), mergeLevels(alt, nil, true, clash)
			if !slices.Equal(x.recs, y.recs) || !slices.Equal(x.dups, y.dups) {
				t.Fatal("full exact original native locator vectors")
			}
			st0, st1 := &packState{levels: stock}, &packState{levels: alt}
			for _, sum := range lookupKeys {
				a, b := st0.best(&sum), st1.best(&sum)
				if a == nil || b == nil || *a != *b {
					t.Fatal("exact actual primary identity")
				}
			}
			t.Logf("publish_only_reference size=%d native_copy=%d alternative_copy=%d native_avg_levels=%.3f alternative_avg_levels=%.3f native_final=%d alternative_final=%d native_wall=%s alternative_wall=%s", profile.size, stockCopied, alternativeCopied, float64(levelStock)/float64(len(capturedLoc636)), float64(levelAlt)/float64(len(capturedLoc636)), len(stock), len(alt), stockWall, altWall)
			var queries [][32]byte
			for i := 0; i < 8192; i++ {
				queries = append(queries, lookupKeys[(i*7919)%len(lookupKeys)], sha256.Sum256([]byte(fmt.Sprintf("local-absent-%d", i))))
				if _, ok := gold[queries[len(queries)-1]]; ok {
					t.Fatal("legitimate absent fixture overlapped")
				}
			}
			out := make([]*locRec, len(queries))
			for round := 0; round < 3; round++ {
				for j := 0; j < 2; j++ {
					arm := (round + j) % 2
					st := st0
					if arm == 1 {
						st = st1
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start = time.Now()
					st.bestMany(queries, out)
					wall := time.Since(start)
					runtime.ReadMemStats(&b)
					for k, r := range out {
						want := st0.best(&queries[k])
						if (r == nil) != (want == nil) || r != nil && *r != *want {
							t.Fatal("exact native batched lookup")
						}
					}
					t.Logf("lookup_holdout size=%d arm=%d round=%d queries=%d wall=%s allocation=%d", profile.size, arm, round, len(queries), wall, b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
