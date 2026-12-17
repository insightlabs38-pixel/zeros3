package main

import (
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type Store struct {
	root  string
	space spaceGate
}
type packUsage struct {
	tier                 tier
	LiveBytes, overhead  int64
	LiveRecords, Records int
	Size                 int64
}

const (
	packRecordBytes = 96
	packHeaderSize  = 16
	packFooterSize  = 64
)

func (u packUsage) fullyDead() bool { return u.Records > 0 && u.LiveRecords == 0 }

type MaintReport struct {
	PacksDeferred                           int
	DeferredSourceBytes, RewriteSourceBytes int64
	SpaceDeferred                           int
}

func ma4958CPU(t *testing.T) int64 {
	var c syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &c); e != nil {
		t.Fatal(e)
	}
	return c.Utime.Nano() + c.Stime.Nano()
}
func TestMA4958StatfsOrderAndParity(t *testing.T) {
	root := t.TempDir()
	for _, x := range []tier{tierHot, tierWarm, tierCold} {
		if e := os.MkdirAll(tierPackDir(root, x), 0700); e != nil {
			t.Fatal(e)
		}
	}
	impl := []func(*Store, []packUsage, *MaintReport) []packUsage{(*Store).maintFitSpace, (*Store).maintFitSpacePaths, (*Store).maintFitSpaceOff, (*Store).maintFitSpace}
	for _, cfg := range []struct {
		name     string
		count    int
		floor    int64
		scripted bool
	}{
		{"small", 7, 4 << 20, false}, {"ext4", 4096, 4 << 20, false}, {"no_floor", 4096, 0, false},
		{"shifting", 4096, -1, true}, {"disabled_scripted", 4096, 0, true},
	} {
		t.Run(cfg.name, func(t *testing.T) {
			var us []packUsage
			for i := 0; i < cfg.count; i++ {
				c := tier(i % 3)
				if cfg.scripted && i%21 == 0 {
					c = tier(255)
				}
				live := 1 + i%4
				if i%17 == 0 {
					live = 0
				}
				us = append(us, packUsage{tier: c, LiveBytes: int64(i%31) * 123, overhead: 64, Size: 1 << 20, LiveRecords: live, Records: 4})
			}
			wantCopy := slices.Clone(us)
			var order []string
			reads := 0
			sample := func(p string) (int64, int64, error) {
				if !cfg.scripted {
					return statfsSpace(p)
				}
				if reads%17 == 0 {
					return 0, 0, syscall.ENOENT
				}
				return int64(reads*17%rCap) * 4096, 1 << 32, nil
			}
			makeStat := func(reference bool, checkOrder bool) func(string) (int64, int64, error) {
				return func(p string) (int64, int64, error) {
					if reference {
						order = append(order, p)
					} else if checkOrder && (reads >= len(order) || p != order[reads]) {
						t.Fatalf("unexpected path %s at %d", p, reads)
					}
					reads++
					return sample(p)
				}
			}
			wantR := MaintReport{RewriteSourceBytes: 1 << 43}
			expected := (&Store{root: root, space: spaceGate{floor: cfg.floor, statfs: makeStat(true, true)}}).maintFitSpace(wantCopy, &wantR)
			n := reads
			if cfg.scripted && cfg.floor != 0 && wantR.SpaceDeferred == 0 {
				t.Fatal("shifting floor didn't defer anything")
			}
			for r := 0; r < 8; r++ {
				for j := 0; j < 4; j++ {
					arm := (r + j) % 4
					v := slices.Clone(us)
					reads = 0
					// Absolute ext4 space stays above these deliberately small test allocations;
					// a scripted callback separately verifies every shifting/failed enabled check.
					s := &Store{root: root, space: spaceGate{floor: cfg.floor, statfs: makeStat(false, true)}}
					rep := MaintReport{RewriteSourceBytes: 1 << 43}
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					cpu := ma4958CPU(t)
					ts := time.Now()
					out := impl[arm](s, v, &rep)
					ns := time.Since(ts).Nanoseconds()
					cpu = ma4958CPU(t) - cpu
					runtime.ReadMemStats(&b)
					shouldRead := n
					if arm == 2 && cfg.floor == 0 {
						shouldRead = 0
					}
					if !slices.Equal(out, expected) || rep != wantR || reads != shouldRead {
						t.Fatalf("different plan: arm=%d dropped=%d/%d checks=%d/%d", arm, rep.SpaceDeferred, wantR.SpaceDeferred, reads, shouldRead)
					}
					t.Logf("MA4958 shape=%s r=%d arm=%d kept=%d refused=%d checks=%d alloc=%d cpu_ns=%d ns=%d", cfg.name, r, arm, len(out), rep.SpaceDeferred, reads, b.TotalAlloc-a.TotalAlloc, cpu, ns)
				}
			}
		})
	}
}

const rCap = 4096
