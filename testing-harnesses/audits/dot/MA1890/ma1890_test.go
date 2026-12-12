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

func ma1890CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1890FullVerifyAuthorityHoldout(t *testing.T) {
	defer func() { ma1890Mode = 0 }()
	seed, e := os.ReadFile(os.Getenv("MA1890_CORPUS"))
	mustOK(t, e)
	for _, shape := range []struct {
		name            string
		width, families int
	}{
		{"small-many", 92 << 10, 7}, {"wide-fewer", 1750 << 10, 3}, {"no-authority", 184 << 10, 5},
	} {
		t.Run(shape.name, func(t *testing.T) {
			l := newAuthLab(t)
			for f := range shape.families {
				off := (f * 517127) % (len(seed) - shape.width)
				b := bytes.Clone(seed[off : off+shape.width])
				for ver := range 4 {
					l.put(fmt.Sprintf("fam-%d/v-%d", f, ver), b)
					b = b5Mutate(b, uint64(70110+f*1000+ver), 6)
				}
			}
			l.reclaim()
			if shape.name != "no-authority" {
				rep := l.migrate(AuthPolicy{MaxDepth: 2, MaxBases: 1, MinSaving: .01,
					MinObject: 16 << 10, AllowDelta: true, NoReadCost: true})
				if rep.Admitted < shape.families {
					t.Fatalf("not enough authored bodies: %d", rep.Admitted)
				}
				l.reclaim()
				l.exact("byte-exact after migration")
			}
			rr, e := l.s.computeReachability(false)
			mustOK(t, e)
			if shape.name != "no-authority" && len(rr.AuthLive) < shape.families {
				t.Fatalf("not enough live bodies: %d", len(rr.AuthLive))
			}
			var want []byte
			for rep := range 4 {
				for step := range 3 {
					mode := (rep + step) % 3
					ma1890Mode = mode
					runtime.GC()
					var mem0, mem1 runtime.MemStats
					runtime.ReadMemStats(&mem0)
					start := time.Now()
					cpu := ma1890CPU(t)
					res, e := l.s.Verify(true)
					mustOK(t, e)
					cpu = ma1890CPU(t) - cpu
					wall := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&mem1)
					if res.AuthoritiesVerified != len(rr.AuthLive) || len(res.Issues) != 0 {
						t.Fatal("authority proof failed", res)
					}
					got, e := json.Marshal(res)
					mustOK(t, e)
					if !res.OK() {
						t.Fatal(res.Issues)
					}
					if want == nil {
						want = slices.Clone(got)
					}
					if !bytes.Equal(want, got) {
						t.Fatal("complete Verify report differed")
					}
					t.Logf("MA1890 row shape=%s rep=%d mode=%d bodies=%d cpu_ns=%d wall_ns=%d alloc=%d mallocs=%d", shape.name, rep, mode, len(rr.AuthLive), cpu, wall, mem1.TotalAlloc-mem0.TotalAlloc, mem1.Mallocs-mem0.Mallocs)
				}
			}
		})
	}
}
