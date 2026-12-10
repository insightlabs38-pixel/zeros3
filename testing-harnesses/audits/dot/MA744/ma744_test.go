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

func TestMA744NativeProjection(t *testing.T) {
	p := os.Getenv("MA744_NAMES")
	if p == "" {
		t.Skip("set MA744_NAMES")
	}
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(names) != 2880 {
		t.Fatal("expected real names")
	}
	defer func() { ma744Count = false; ma744Enabled = false }()
	fingerprint := func(r reachabilityResult) [32]byte {
		r.materializeChunkMaps()
		if !r.OK() || !r.JournalOK {
			t.Fatal("unhealthy result")
		}
		b, e := json.Marshal(r)
		mustOK(t, e)
		return sha256.Sum256(b)
	}
	const keys = 480
	for _, depth := range []int{0, 6} {
		root := t.TempDir()
		w, e := openStore(root, true, true)
		mustOK(t, e)
		mustOK(t, w.CreateBucket("b"))
		for rev := 0; rev <= depth; rev++ {
			for i := range keys {
				_, e = w.PutObject("b", names[6*i], p1cBody(rev*keys+i, 140), "", nil)
				mustOK(t, e)
			}
		}
		w.sealSegments()
		mustOK(t, w.nsConsolidate(true))
		mustOK(t, w.Close())
		if depth > 0 {
			for round := range 9 {
				for slot := range 3 {
					ma744Count = (round+slot)%2 != 0
					runtime.GC()
					t0, c0 := time.Now(), df61CPU()
					a, e := openStore(root, false, true)
					mustOK(t, e)
					wall, cpu := time.Since(t0), df61CPU()-c0
					if a.ns.gen == nil {
						t.Fatal("open lane not adopted")
					}
					want := 0
					if ma744Count {
						want = 1 + depth*keys
					}
					if a.ns.gen.ma744VerifiedVersionsPlusOne != want {
						t.Fatalf("adoption count wanted %d", want)
					}
					t.Logf("MA744Open depth=%d round=%d slot=%d fast=%t cpu_us=%d wall_us=%d", depth, round, slot, ma744Count, cpu.Microseconds(), wall.Microseconds())
					mustOK(t, a.Close())
				}
			}
		}
		for _, lane := range []string{"checkpoint", "replay", "tail", "unknown"} {
			if depth == 0 && lane != "checkpoint" {
				continue
			}
			wantVersions := keys * depth
			if lane == "tail" {
				v, e := openStore(root, true, true)
				mustOK(t, e)
				for i := range 48 {
					_, e = v.PutObject("b", names[6*i*7], []byte("tail item"), "", nil)
					mustOK(t, e)
				}
				v.sealSegments()
				mustOK(t, v.Close())
				wantVersions += 48
			}
			if lane == "unknown" {
				wantVersions += 48
			}
			ma744Count = lane != "unknown"
			cp := lane != "replay"
			r, e := openStore(root, false, cp)
			mustOK(t, e)
			if (r.ns.gen != nil) != cp {
				t.Fatal("open mode")
			}
			if lane == "tail" && r.ns.histMut.n == 0 {
				t.Fatal("missing journal history overlay")
			}
			if lane == "checkpoint" && r.ns.histMut.n != 0 {
				t.Fatal("unexpected history overlay")
			}
			expectProject := depth > 0 && lane == "checkpoint"
			var want, wantObs [32]byte
			for _, fast := range []bool{false, true} {
				ma744Enabled = fast
				before := ma744Projected
				q, e := r.reachabilityScan(false, nil)
				mustOK(t, e)
				if q.HistoricalRootCount != wantVersions {
					t.Fatalf("lane %s versions %d want %d", lane, q.HistoricalRootCount, wantVersions)
				}
				if (ma744Projected > before) != (fast && expectProject) {
					t.Fatal("wrong admission", lane, fast)
				}
				sig := fingerprint(q)
				if !fast {
					want = sig
				} else if sig != want {
					t.Fatal("reachable roots differ", lane)
				}
				var buf bytes.Buffer
				enc := json.NewEncoder(&buf)
				before = ma744Projected
				obs, e := r.reachabilityScan(false, func(s rootScope, b, k string, c []chunkRef) { mustOK(t, enc.Encode([]any{s, b, k, c})) })
				mustOK(t, e)
				if before != ma744Projected || fingerprint(obs) != want {
					t.Fatal("observer behavior changed")
				}
				sig = sha256.Sum256(buf.Bytes())
				if !fast {
					wantObs = sig
				} else if sig != wantObs {
					t.Fatal("observer order differs")
				}
			}
			for round := range 9 {
				for slot := range 3 {
					ma744Enabled = (round+slot)%2 != 0
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0, c0 := time.Now(), df61CPU()
					before := ma744Projected
					for range 4 {
						q, e := r.reachabilityScan(false, nil)
						mustOK(t, e)
						if q.HistoricalRootCount != wantVersions {
							t.Fatal("timed membership differs")
						}
					}
					wall, cpu := time.Since(t0), df61CPU()-c0
					runtime.ReadMemStats(&b)
					n := ma744Projected - before
					if (n == 4) != (ma744Enabled && expectProject) {
						t.Fatalf("timed admission %d", n)
					}
					t.Logf("MA744Scan lane=%s depth=%d round=%d slot=%d fast=%t projected=%d cpu_us=%d wall_us=%d alloc_B=%d", lane, depth, round, slot, ma744Enabled, n, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
			mustOK(t, r.Close())
		}
	}
}
