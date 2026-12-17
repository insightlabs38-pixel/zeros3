package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma4950CPU(t *testing.T) int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		t.Fatal(e)
	}
	return u.Utime.Nano() + u.Stime.Nano()
}
func ma4950OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

func TestMA4950CleanerFileInventory(t *testing.T) {
	const count = 2048
	dir := t.TempDir()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	st := &packState{gone: make([]uint64, count/64)}
	for i := 0; i < count; i++ {
		path := filepath.Join(dir, fmt.Sprintf("%05d.pack", i))
		if i%19 != 0 {
			ma4950OK(t, os.WriteFile(path, []byte("local timing control"), 0600))
			m := now.Add(-time.Duration(i%73) * 24 * time.Hour)
			if i%17 == 0 {
				m = now.Add(time.Hour)
			}
			ma4950OK(t, os.Chtimes(path, m, m))
		}
		st.packs = append(st.packs, packInfo{path: path})
		if i%89 == 0 {
			st.gone[i/64] |= 1 << uint(i%64)
		}
	}
	for _, shape := range []struct {
		name    string
		width   int
		costs   remoteCleaning
		live    int64
		allFull bool
	}{
		{"alllive", 4, remoteCleaning{StorageGBMonth: .02, ReadGB: .01, MinStorageDays: 30}, 440_000, true},
		{"short", 4, remoteCleaning{StorageGBMonth: .02, HorizonDays: 7}, 440_000, false},
		{"grouped", 4, remoteCleaning{StorageGBMonth: .02, ReadGB: .015, MinStorageDays: 35, GetPer1000: .0001}, 440_000, false},
		{"singleton", 1, remoteCleaning{StorageGBMonth: .02, ReadGB: .015, MinStorageDays: 35, GetPer1000: .0001}, 440_000, false},
	} {
		t.Run(shape.name, func(t *testing.T) {
			var us []packUsage
			for i, p := range st.packs {
				if i%47 != 0 {
					registerRemoteBody(p.path, &remoteBody{root: dir, side: remoteSidecar{Key: fmt.Sprintf("f-%d", i/shape.width), Size: 1_000_000, ObjectSize: int64(shape.width) * 1_000_000}})
					defer unregisterRemoteBody(p.path)
				}
				if !shape.allFull && i%13 != 0 && !st.isGone(uint32(i)) {
					n := shape.live
					if i%5 == 0 {
						n = 23_000
					}
					if i%7 == 0 {
						n = 910_000
					}
					us = append(us, packUsage{idx: int32(i), LiveRecords: 1, LiveBytes: n})
				}
			}
			var expectedRep MaintReport
			expected := ma4950Select(&shape.costs, st, us, &expectedRep, now, os.Stat, false)
			if len(expected) < 1900 {
				t.Fatalf("fixture skipped almost all members: %d", len(expected))
			}
			if shape.name == "short" && expectedRep.RemoteCleanObjects == 0 || shape.name == "alllive" && expectedRep.RemoteCleanObjects != 0 {
				t.Fatalf("bad decision fixture %+v", expectedRep)
			}
			for r := 0; r < 6; r++ {
				for j := 0; j < 3; j++ {
					arm := (r + j) % 3
					stats := 0
					stat := func(p string) (os.FileInfo, error) { stats++; return os.Stat(p) }
					var rep MaintReport
					var start, end runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&start)
					cpu := ma4950CPU(t)
					ts := time.Now()
					got := ma4950Select(&shape.costs, st, us, &rep, now, stat, arm == 1)
					ns := time.Since(ts).Nanoseconds()
					cpu = ma4950CPU(t) - cpu
					runtime.ReadMemStats(&end)
					if !maps.Equal(got, expected) || rep.RemoteCleanObjects != expectedRep.RemoteCleanObjects {
						t.Fatalf("shape=%s arm=%d selected=%d want=%d", shape.name, arm, rep.RemoteCleanObjects, expectedRep.RemoteCleanObjects)
					}
					if (arm != 1 && stats != len(expected)) || (arm == 1 && shape.name == "short" && stats != 0) {
						t.Fatalf("unexpected stats=%d arm=%d", stats, arm)
					}
					t.Logf("MA4950 shape=%s r=%d arm=%d stats=%d selected=%d members=%d alloc=%d cpu_ns=%d ns=%d", shape.name, r, arm, stats, rep.RemoteCleanObjects, len(got), end.TotalAlloc-start.TotalAlloc, cpu, ns)
				}
			}
		})
	}
}
