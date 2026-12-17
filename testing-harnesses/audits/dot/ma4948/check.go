package main

import (
	"bytes"
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma4948CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4948IndependentCheckpointOpen(t *testing.T) {
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "on")
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("history"))
	const rows, depth = 640, 9
	for v := 0; v < depth; v++ {
		for i := 0; i < rows; i++ {
			func() {
				defer s.beginOp()()
				data := bytes.Repeat([]byte{byte(i % 31), byte(v), 71}, 11+v)
				in, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
				mustOK(t, e)
				_, e = s.commitIngested("history", fmt.Sprintf("r/%05d", i), in, "application/octet-stream", nil, putCondition{})
				mustOK(t, e)
			}()
		}
	}
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
	defer ma4948ValidateSizes.Store(false)
	for r := -1; r < 6; r++ {
		for k := range 3 {
			arm := (r + k + 3) % 3
			ma4948ValidateSizes.Store(arm == 1)
			runtime.GC()
			checked := ma4948Rows.Load()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu, start := ma4948CPU(t), time.Now()
			s, e := OpenStoreSharedPrefix(dir)
			wall := time.Since(start).Nanoseconds()
			cpu = ma4948CPU(t) - cpu
			runtime.ReadMemStats(&b)
			mustOK(t, e)
			seen := ma4948Rows.Load() - checked
			if seen != rows {
				t.Fatalf("checkpoint validation did not visit all folded rows: %d", seen)
			}
			if s.ns.hist == nil || s.ns.hist.dir.Rows != rows || s.ns.histMut.n != 0 || s.Degraded() != nil {
				t.Fatal("not a healthy folded reopen")
			}
			for _, key := range []string{"r/00000", "r/00321", "r/00639"} {
				vv, current, e := s.ListVersions("history", key)
				mustOK(t, e)
				if len(vv) != depth-1 || current == nil {
					t.Fatal("reopened retained data changed")
				}
			}
			mustOK(t, s.Close())
			if r >= 0 {
				t.Logf("MA4948 rows=%d r=%d arm=%d alloc=%d cpu_ns=%d ns=%d decoded=%d", rows, r, arm, b.TotalAlloc-a.TotalAlloc, cpu, wall, seen)
			}
		}
	}
}
