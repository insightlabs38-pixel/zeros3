package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA737FusedRoots(t *testing.T) {
	p := os.Getenv("MA737_NAMES")
	if p == "" {
		t.Skip("set MA737_NAMES")
	}
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	keys := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(keys) != 2880 {
		t.Fatal("expected names")
	}
	pin := func(rr reachabilityResult) [32]byte {
		rr.materializeChunkMaps()
		if !rr.JournalOK || !rr.OK() {
			t.Fatal("fixture not healthy")
		}
		b, e := json.Marshal(rr)
		mustOK(t, e)
		return sha256.Sum256(b)
	}
	defer func() { ma737Mode = 0; ma737Meter = nil }()
	for _, depth := range []int{0, 3} {
		root := t.TempDir()
		w, e := openStore(root, true, true)
		mustOK(t, e)
		mustOK(t, w.CreateBucket("b"))
		n := 720
		for rev := 0; rev <= depth; rev++ {
			for i := range n {
				_, e := w.PutObject("b", keys[4*i], p1cBody(rev*n+i, 170), "", nil)
				mustOK(t, e)
			}
		}
		w.sealSegments()
		mustOK(t, w.nsConsolidate(true))
		mustOK(t, w.Close())
		var want [32]byte
		for _, cp := range []bool{false, true} {
			r, e := openStore(root, false, cp)
			mustOK(t, e)
			if (r.ns.gen != nil) != cp {
				t.Fatal("open mode not selected")
			}
			var obsHash [32]byte
			for mode := range 4 {
				ma737Mode = mode
				rr, e := r.reachabilityScan(false, nil)
				mustOK(t, e)
				if rr.CurrentRootCount != n || rr.HistoricalRootCount != n*depth {
					t.Fatalf("wrong count %d %d", rr.CurrentRootCount, rr.HistoricalRootCount)
				}
				got := pin(rr)
				if !cp && mode == 0 {
					want = got
				} else if got != want {
					t.Fatal("reachability output changed")
				}
				var buf bytes.Buffer
				enc := json.NewEncoder(&buf)
				observer := func(s rootScope, b, k string, ch []chunkRef) { mustOK(t, enc.Encode([]any{s, b, k, ch})) }
				obs, e := r.reachabilityScan(false, observer)
				mustOK(t, e)
				if pin(obs) != want {
					t.Fatal("observed result changed")
				}
				digest := sha256.Sum256(buf.Bytes())
				if mode == 0 {
					obsHash = digest
				} else if digest != obsHash {
					t.Fatal("observer order changed")
				}
			}
			for round := range 9 {
				for slot := range 4 {
					ma737Mode = (slot + round) % 4
					runtime.GC()
					var mm [2]uint64
					ma737Meter = &mm
					_, e := r.reachabilityScan(false, nil)
					mustOK(t, e)
					ma737Meter = nil
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c0, start := df61CPU(), time.Now()
					var rr reachabilityResult
					for range 4 {
						rr, e = r.reachabilityScan(false, nil)
						if e != nil {
							t.Fatal(e)
						}
					}
					wall, cpu := time.Since(start), df61CPU()-c0
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if rr.HistoricalRootCount != n*depth {
						t.Fatal("timed count")
					}
					t.Logf("MA737 checkpoint=%t depth=%d arm=%d round=%d slot=%d cpu_us=%d wall_us=%d alloc_B=%d history_B=%d history_mallocs=%d", cp, depth, ma737Mode, round, slot, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, mm[0], mm[1])
				}
			}
			mustOK(t, r.Close())
		}
	}
}
