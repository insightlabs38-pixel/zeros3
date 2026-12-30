package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"sort"
	"testing"
	"time"
)

func TestBacklogNativeGitFrameGCCost4100(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rec struct {
		PackSHA   string
		PackBytes int64
		Objects   []struct {
			ID, Base string
			Bytes    int64
			Depth    int
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4090/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rec))
	pack, e := os.ReadFile(os.Getenv("ZS4100_INPUT"))
	must(e)
	if int64(len(pack)) != rec.PackBytes || fmt.Sprintf("%x", sha256.Sum256(pack)) != rec.PackSHA {
		t.Fatal("source")
	}
	parse := func() *repGTPack {
		p, e := repGTParsePackAt(bytes.NewReader(pack), int64(len(pack)), repGTSHA1, repGTDefaultLimits())
		must(e)
		return p
	}
	verify := func(p *repGTPack) {
		t.Helper()
		for i, q := range rec.Objects {
			v := p.Entries[i]
			if fmt.Sprintf("%x", v.ID) != q.ID || v.Depth != q.Depth || v.RSize != q.Bytes {
				t.Fatal("source entry")
			}
			if q.Base != "" && fmt.Sprintf("%x", p.Entries[v.Base].ID) != q.Base {
				t.Fatal("base")
			}
		}
	}
	cpu := func() float64 {
		m := []metrics.Sample{{Name: "/cpu/classes/gc/total:cpu-seconds"}}
		metrics.Read(m)
		if m[0].Value.Kind() != metrics.KindFloat64 {
			t.Fatal("GC CPU metric")
		}
		return m[0].Value.Float64()
	}
	p := parse()
	expected, e := p.stockResolve4091()
	must(e)
	verify(p)
	p = nil
	runtime.GC()
	for _, gc := range []int{100, -1} {
		old := debug.SetGCPercent(gc)
		type sample struct {
			wall  int64
			gc    uint32
			pause uint64
			cpu   float64
			alloc uint64
		}
		var arms [2][]sample
		for pair := 0; pair < 6; pair++ {
			for _, candidate := range []bool{pair%2 == 1, pair%2 == 0} {
				p := parse()
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				c0 := cpu()
				start := time.Now()
				var st repGTResolveStats
				var e error
				if candidate {
					st, e = p.Resolve()
				} else {
					st, e = p.stockResolve4091()
				}
				wall := time.Since(start).Nanoseconds()
				c1 := cpu()
				runtime.ReadMemStats(&after)
				must(e)
				verify(p)
				if st != expected {
					t.Fatal("stats")
				}
				i := 0
				if candidate {
					i = 1
				}
				arms[i] = append(arms[i], sample{wall, after.NumGC - before.NumGC, after.PauseTotalNs - before.PauseTotalNs, c1 - c0, after.TotalAlloc - before.TotalAlloc})
				runtime.KeepAlive(p)
			}
		}
		debug.SetGCPercent(old)
		med := func(x []sample, fn func(sample) float64) float64 {
			v := []float64{}
			for _, q := range x {
				v = append(v, fn(q))
			}
			sort.Float64s(v)
			return (v[len(v)/2-1] + v[len(v)/2]) / 2
		}
		for i, a := range arms {
			t.Logf("GOGC=%d clear=%v wallNS=%.0f cycles=%.1f pauseNS=%.0f GCCPU=%.6f totalAlloc=%.0f", gc, i == 1, med(a, func(x sample) float64 { return float64(x.wall) }), med(a, func(x sample) float64 { return float64(x.gc) }), med(a, func(x sample) float64 { return float64(x.pause) }), med(a, func(x sample) float64 { return x.cpu }), med(a, func(x sample) float64 { return float64(x.alloc) }))
		}
	}
}
