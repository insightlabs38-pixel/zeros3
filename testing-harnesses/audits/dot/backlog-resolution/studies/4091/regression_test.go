package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"testing"
	"time"
)

func TestBacklogNativeGitFrameClear4091(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		ID, Base, SHA string
		Bytes         int64
		Depth         int
		Offset        int64
	}
	for _, fixture := range []struct{ id, env string }{{"4082", "ZS4091_BASE"}, {"4090", "ZS4091_HOLD"}} {
		var rec struct {
			PackSHA   string
			PackBytes int64
			Objects   []row
		}
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + fixture.id + "/out/result.json")
		must(e)
		must(json.Unmarshal(b, &rec))
		pack, e := os.ReadFile(os.Getenv(fixture.env))
		must(e)
		if int64(len(pack)) != rec.PackBytes || fmt.Sprintf("%x", sha256.Sum256(pack)) != rec.PackSHA {
			t.Fatal("pack identity")
		}
		parse := func() *repGTPack {
			p, e := repGTParsePackAt(bytes.NewReader(pack), int64(len(pack)), repGTSHA1, repGTDefaultLimits())
			must(e)
			return p
		}
		verify := func(p *repGTPack) {
			t.Helper()
			if len(p.Entries) != len(rec.Objects) {
				t.Fatal("entry count")
			}
			for i, q := range rec.Objects {
				v := p.Entries[i]
				if fmt.Sprintf("%x", v.ID) != q.ID || v.Depth != q.Depth || v.RSize != q.Bytes {
					t.Fatal("entry identity", i)
				}
				if q.Base != "" && fmt.Sprintf("%x", p.Entries[v.Base].ID) != q.Base {
					t.Fatal("base identity", i)
				}
			}
		}
		p := parse()
		expected, e := p.stockResolve4091()
		must(e)
		verify(p)
		// Independent source SHA: compare once outside timed lanes for every candidate object.
		q := parse()
		st, e := q.Resolve()
		must(e)
		verify(q)
		if st != expected {
			t.Fatal("resolve stats")
		}
		for i, r := range rec.Objects {
			b, e := q.Object(i, nil)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA {
				t.Fatal("object bytes", i)
			}
		}
		p = nil
		q = nil
		runtime.GC()
		for _, gc := range []int{25, 100} {
			oldGC := debug.SetGCPercent(gc)
			type sample struct {
				ns          int64
				peak, alloc uint64
			}
			var arm [2][]sample
			for pair := 0; pair < 3; pair++ {
				for _, candidate := range []bool{pair%2 == 1, pair%2 == 0} {
					p := parse()
					runtime.GC()
					var before runtime.MemStats
					runtime.ReadMemStats(&before)
					done := make(chan struct{})
					peakOut := make(chan uint64, 1)
					go func() {
						peak := before.HeapAlloc
						tick := time.NewTicker(time.Millisecond)
						defer tick.Stop()
						for {
							select {
							case <-done:
								var m runtime.MemStats
								runtime.ReadMemStats(&m)
								peakOut <- max(peak, m.HeapAlloc)
								return
							case <-tick.C:
								var m runtime.MemStats
								runtime.ReadMemStats(&m)
								peak = max(peak, m.HeapAlloc)
							}
						}
					}()
					start := time.Now()
					var st repGTResolveStats
					var e error
					if candidate {
						st, e = p.Resolve()
					} else {
						st, e = p.stockResolve4091()
					}
					ns := time.Since(start).Nanoseconds()
					close(done)
					peak := <-peakOut
					var after runtime.MemStats
					runtime.ReadMemStats(&after)
					must(e)
					verify(p)
					if st != expected {
						t.Fatal("exact stats")
					}
					i := 0
					if candidate {
						i = 1
					}
					arm[i] = append(arm[i], sample{ns, peak - before.HeapAlloc, after.TotalAlloc - before.TotalAlloc})
					runtime.KeepAlive(p)
				}
			}
			debug.SetGCPercent(oldGC)
			median := func(x []sample, which int) uint64 {
				v := []uint64{}
				for _, q := range x {
					switch which {
					case 0:
						v = append(v, uint64(q.ns))
					case 1:
						v = append(v, q.peak)
					case 2:
						v = append(v, q.alloc)
					}
				}
				sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
				return v[len(v)/2]
			}
			t.Logf("actual %s GOGC=%d depth=%d pairs=3 wallNS=%d/%d sampledPeakDelta=%d/%d allocation=%d/%d", fixture.id, gc, expected.MaxDepth, median(arm[0], 0), median(arm[1], 0), median(arm[0], 1), median(arm[1], 1), median(arm[0], 2), median(arm[1], 2))
		}
	}
}
