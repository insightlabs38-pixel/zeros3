package main

import (
	"bytes"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var ma4014Mode atomic.Int32
var ma4014Watch func(ncNumcoreDecStats, int64)

func TestMA4014SignedZN7Pieces(t *testing.T) {
	defer ma4014Mode.Store(0)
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
	var payload, raw, windows, output atomic.Int64
	ma4014Watch = func(s ncNumcoreDecStats, filled int64) {
		if !active.Load() {
			return
		}
		payload.Add(s.PayloadBytes)
		raw.Add(s.RawBaseBytes)
		windows.Add(s.Windows)
		output.Add(filled)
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
			var ref [3]int64
			expectSet := false
			for j := range n {
				for _, m := range []int32{int32(j % 2), 1 - int32(j%2)} {
					ma4014Mode.Store(m)
					payload.Store(0)
					raw.Store(0)
					windows.Store(0)
					output.Store(0)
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
					p, rrr, w, h := payload.Load(), raw.Load(), windows.Load(), output.Load()
					if w < 1 || h != int64(q.n) {
						t.Fatalf("different decoded extent: %d of %d", h, q.n)
					}
					counts := [3]int64{p, rrr, w}
					if expectSet && ref != counts {
						t.Fatal("byte or decode work changed")
					}
					ref = counts
					expectSet = true
					t.Logf("MA4014 price shape=%s round=%d arm=%d ns=%d alloc=%d payload=%d raw=%d decoded=%d filled=%d", q.name, j, m, ns, b.TotalAlloc-a.TotalAlloc, p, rrr, w, h)
				}
			}
			t.Logf("MA4014 exact: %s signed ZN7 bytes without fallback", q.name)
		})
	}
}
