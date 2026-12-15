package main

import (
	"bytes"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var ma4050Mode atomic.Int32
var ma4050Watch func(ncNumcoreDecStats, int64, int64)

func TestMA4050SignedZN7Factorial(t *testing.T) {
	defer ma4050Mode.Store(0)
	t.Setenv("ZEROS3_ZN7_WORKERS", "1")
	l := zn7Lab(t, 4)
	l.reclaim()
	// The sibling-object fixture uses the legacy group migrator to
	// guarantee a real ZN7 record. Keep this reader test independent
	// of the global optimizer's key-family choices.
	l.migrate(AuthPolicy{MinSaving: 0.05, MaxDepth: 2, MaxBases: 2, MaxReadAmp: -1, AllowDelta: true})
	l.reclaim()
	var key string
	for i := range 4 {
		name := fmt.Sprintf("model/v%d.safetensors", i)
		h := sha256Sum(l.want[name])
		rec, e := l.s.authLoad(h)
		mustOK(t, e)
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		c := l.s.newAuthCtx()
		ok := authZN7IsContainer(c, rec)
		c.close()
		if ok {
			key = name
			break
		}
	}
	if key == "" {
		t.Fatal("no genuine ZN7 record selected")
	}
	l.s.SetAuthorityCache(0)
	want := l.want[key]
	signed := gf2SignedReader(t, l)
	var active atomic.Bool
	var payload, raw, windows, maxHeld, maxWithin atomic.Int64
	ma4050Watch = func(s ncNumcoreDecStats, held, within int64) {
		if !active.Load() {
			return
		}
		payload.Add(s.PayloadBytes)
		raw.Add(s.RawBaseBytes)
		windows.Add(s.Windows)
		for q := maxHeld.Load(); held > q; q = maxHeld.Load() {
			if maxHeld.CompareAndSwap(q, held) {
				break
			}
		}
		for q := maxWithin.Load(); within > q; q = maxWithin.Load() {
			if maxWithin.CompareAndSwap(q, within) {
				break
			}
		}
	}
	defer func() { active.Store(false) }()
	for _, q := range []struct {
		name  string
		at, n int
	}{
		{"tiny", 47 << 10, 4096}, {"cross-edge", (512 << 10) - 8191, 128 << 10},
		{"piece-reuse", 64 << 10, 1024 << 10}, {"wide", 19 << 10, len(want) - (64 << 10)},
	} {
		t.Run(q.name, func(t *testing.T) {
			if q.at < 0 || q.at+q.n > len(want) {
				t.Fatal("fixture request overflows")
			}
			n := 5
			if testRace {
				n = 1
			}
			ref := map[int64][3]int64{}
			for j := range n {
				for k := range 4 {
					m := int32((j + k) % 4)
					ma4050Mode.Store(m)
					payload.Store(0)
					raw.Store(0)
					windows.Store(0)
					maxHeld.Store(0)
					maxWithin.Store(0)
					rr, fallback := l.s.auth.rangeReads.Load(), l.s.auth.fallbacks.Load()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					clock := time.Now()
					active.Store(true)
					got := signed(key, q.at, q.n)
					active.Store(false)
					ns := time.Since(clock).Nanoseconds()
					runtime.ReadMemStats(&b)
					if !bytes.Equal(got, want[q.at:q.at+q.n]) {
						t.Fatal("different signed range bytes")
					}
					if l.s.auth.rangeReads.Load()-rr != 1 || l.s.auth.fallbacks.Load() != fallback {
						t.Fatal("range bypassed ZN7 authority")
					}
					p, rrr, w, h := payload.Load(), raw.Load(), windows.Load(), maxHeld.Load()
					limit := [4]int64{0, 256 << 10, 0, 256 << 10}[m]
					if q.n <= authReadPiece {
						limit = 0
					}
					in := maxWithin.Load()
					if w < 1 || h > limit || in > 16<<20 || h > in {
						t.Fatalf("unexpected bounds: %d, %d, %d", w, h, in)
					}
					counts := [3]int64{p, rrr, w}
					if old, ok := ref[int64(m&1)]; ok && old != counts {
						t.Fatal("destination mode changed decode work or request state")
					}
					ref[int64(m&1)] = counts
					t.Logf("MA4050 price shape=%s round=%d arm=%d ns=%d alloc=%d payload=%d raw=%d decoded=%d held=%d within=%d", q.name, j, m, ns, b.TotalAlloc-a.TotalAlloc, p, rrr, w, h, in)
				}
			}
			t.Logf("MA4050 exact: %s signed ZN7 bytes without fallback", q.name)
		})
	}

	t.Run("concurrent", func(t *testing.T) {
		t.Setenv("ZEROS3_ZN7_WORKERS", "2")
		for _, m := range []int32{0, 1, 2, 3} {
			ma4050Mode.Store(m)
			fallback, reads := l.s.auth.fallbacks.Load(), l.s.auth.rangeReads.Load()
			var wg sync.WaitGroup
			ready := make(chan struct{})
			for k := range 4 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-ready
					at, n := k*1229+(501<<10), 550<<10
					got := signed(key, at, n)
					if !bytes.Equal(got, want[at:at+n]) {
						t.Errorf("concurrent signed bytes changed in arm %d", m)
					}
				}()
			}
			close(ready)
			wg.Wait()
			if l.s.auth.fallbacks.Load() != fallback || l.s.auth.rangeReads.Load()-reads != 4 {
				t.Fatal("concurrent request bypassed authority")
			}
		}
		t.Log("MA4050 exact: four concurrent signed ranges per arm")
	})
}
