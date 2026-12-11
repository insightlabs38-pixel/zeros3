package main

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"testing"
	"time"
)

func TestMA1417RawScreen(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, c := range []struct {
		tag                 string
		n, w, pack, deleted int
	}{
		{"many-small-mixed", 3200, 640, 320, 7},
		{"wide-cold-mixed", 180, 90000, 30, 3},
		{"dense-near-budget", 6000, 1180, 3000, 0},
	} {
		t.Run(c.tag, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			for i := range c.n {
				w := c.w + (i%5)*77
				data := df72Text(i+9000, w)
				if i%4 == 0 {
					data = b4Body(i+9000, w)
				}
				_, e = s.PutObject("b", fmt.Sprintf("k-%07d", i), data, "application/octet-stream", nil)
				mustOK(t, e)
				if (i+1)%c.pack == 0 {
					s.sealSegments()
				}
			}
			s.sealSegments()
			if c.deleted != 0 {
				for i := 0; i < c.n; i += c.deleted {
					mustOK(t, s.DeleteObject("b", fmt.Sprintf("k-%07d", i)))
				}
				k := 0
				prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &k})
				mustOK(t, e)
				mustOK(t, s.ApplyHistoryPrune(&prune))
			}
			rr, e := s.reachabilityScan(false, nil)
			mustOK(t, e)
			live := rr.liveSet()
			st := s.packSnap()
			var cases []packUsage
			for _, u := range s.packUsagesLive(live) {
				if u.rawCandidate() {
					cases = append(cases, u)
				}
			}
			if len(cases) < 2 {
				t.Fatalf("need real eligible pack controls: %d", len(cases))
			}
			type result struct {
				ratio float64
				reads int64
				short bool
				seen  [rawSampleStrata][32]byte
			}
			run := func(mode int, k uint8, limits []int64, trace bool) []result {
				r := newRawSampler(st, live, k)
				defer r.close()
				out := make([]result, 0, len(cases)*len(limits))
				for _, u := range cases {
					for _, limit := range limits {
						before := r.read
						rf := r.saving
						if mode == 1 {
							rf = r.savingBatched
						}
						var sampled [rawSampleStrata][32]byte
						if trace {
							ix := 0
							r.ma1417Visit = func(id [32]byte) { sampled[ix] = id; ix++ }
						}
						f, e := rf(u, limit)
						short := errors.Is(e, errRawSampleBudget)
						if e != nil && !short {
							t.Fatal(e)
						}
						out = append(out, result{f, r.read - before, short, sampled})
					}
				}
				return out
			}
			ref := run(0, 0, []int64{0, 64, 1024, 64 << 10, math.MaxInt64}, true)
			check := func(a, b []result) {
				if len(a) != len(b) {
					t.Fatal("result length")
				}
				for i, x := range a {
					y := b[i]
					if math.Float64bits(x.ratio) != math.Float64bits(y.ratio) || x.reads != y.reads || x.short != y.short || x.seen != y.seen {
						t.Fatalf("sample difference on index %d: %v != %v", i, x, y)
					}
				}
			}
			limits := []int64{0, 64, 1024, 64 << 10, math.MaxInt64}
			check(ref, run(1, 0, limits, true))
			check(run(0, 15, limits, true), run(1, 15, limits, true))
			expected := run(0, 0, []int64{math.MaxInt64}, false)
			for pair := range 7 {
				for slot := range 2 {
					mode := (slot + pair) % 2
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					started := time.Now()
					got := run(mode, 0, []int64{math.MaxInt64}, false)
					dur := time.Since(started)
					runtime.ReadMemStats(&b)
					check(expected, got)
					n := int64(0)
					for _, r := range got {
						n += r.reads
					}
					t.Logf("MA1417 shape=%s pair=%d mode=%d candidates=%d read=%d ns=%d alloc=%d", c.tag, pair, mode, len(got), n, dur.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
