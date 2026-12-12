//go:build linux

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1887CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1887AuthorityVerifyWork(t *testing.T) {
	defer func() { ma1887Mode = 0 }()
	seed, e := os.ReadFile(os.Getenv("MA1887_CORPUS"))
	mustOK(t, e)
	for _, shape := range []struct {
		name            string
		width, families int
	}{
		{"small-many", 112 << 10, 5}, {"wide-fewer", 1300 << 10, 4},
	} {
		t.Run(shape.name, func(t *testing.T) {
			l := newAuthLab(t)
			for f := range shape.families {
				off := (f * 223313) % (len(seed) - shape.width)
				b := bytes.Clone(seed[off : off+shape.width])
				for ver := range 4 {
					l.put(fmt.Sprintf("fam-%d/v-%d", f, ver), b)
					b = b5Mutate(b, uint64(70110+f*1000+ver), 6)
				}
			}
			l.reclaim()
			rep := l.migrate(AuthPolicy{MaxDepth: 2, MaxBases: 1, MinSaving: .01,
				MinObject: 16 << 10, AllowDelta: true, NoReadCost: true})
			if rep.Admitted < shape.families {
				t.Fatalf("not enough authored bodies: %d", rep.Admitted)
			}
			l.reclaim()
			l.exact("byte-exact after migration")
			rr, e := l.s.computeReachability(false)
			mustOK(t, e)
			if len(rr.AuthLive) < shape.families {
				t.Fatalf("not enough live bodies: %d", len(rr.AuthLive))
			}
			var want, fullWant []byte
			for rep := range 4 {
				for step := range 3 {
					mode := (rep + step) % 3
					ma1887Mode = mode
					runtime.GC()
					var mem0, mem1 runtime.MemStats
					runtime.ReadMemStats(&mem0)
					start := time.Now()
					cpu := ma1887CPU(t)
					var res VerifyResult
					l.s.verifyBodiesDeep(rr, &res)
					cpu = ma1887CPU(t) - cpu
					wall := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&mem1)
					if res.AuthoritiesVerified != len(rr.AuthLive) || len(res.Issues) != 0 {
						t.Fatal("authority proof failed", res)
					}
					got, e := json.Marshal(res)
					mustOK(t, e)
					full, e := l.s.Verify(true)
					mustOK(t, e)
					if !full.OK() {
						t.Fatal(full.Issues)
					}
					raw, e := json.Marshal(full)
					mustOK(t, e)
					if want == nil {
						want = slices.Clone(got)
						fullWant = slices.Clone(raw)
					}
					if !bytes.Equal(want, got) || !bytes.Equal(fullWant, raw) {
						t.Fatal("report differed")
					}
					t.Logf("MA1887 row shape=%s rep=%d mode=%d bodies=%d cpu_ns=%d wall_ns=%d alloc=%d mallocs=%d", shape.name, rep, mode, len(rr.AuthLive), cpu, wall, mem1.TotalAlloc-mem0.TotalAlloc, mem1.Mallocs-mem0.Mallocs)
				}
			}
		})
	}
}
