//go:build df48lab

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestDF48MaintScale (Phase A): online maintenance pass cost by population, object size mix and changed fraction.
// ZEROS3_DF48_MAINT=n1,n2 objects; ZEROS3_DF48_SIZE=bytes (default 8192; 1024 lands in packs);
// ZEROS3_DF48_PROF=dir writes a CPU profile of the noop passes per population.
func TestDF48MaintScale(t *testing.T) {
	spec := os.Getenv("ZEROS3_DF48_MAINT")
	if spec == "" {
		t.Skip("set ZEROS3_DF48_MAINT=n1,n2,...")
	}
	size := 8 << 10
	if v := os.Getenv("ZEROS3_DF48_SIZE"); v != "" {
		fmt.Sscan(v, &size)
	}
	prof := os.Getenv("ZEROS3_DF48_PROF")
	if prof != "" {
		runtime.MemProfileRate = 64 << 10
	}
	fmt.Println("objects\tsize\tpass\tchanged\twall_ms\tcpu_ms\talloc_mib\tmark_us\tscan_ms\tidle\tcand_packs\tpacks_written\tpacks_retired\tchunks_deleted\tmanifests_deleted\tbytes_reclaimed")
	for _, f := range strings.Split(spec, ",") {
		var n int
		fmt.Sscan(f, &n)
		dir := t.TempDir()
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		for i := range n {
			_, err := s.PutObject("b", fmt.Sprintf("o%07d", i), genRandomBytes(int64(i)+1, size), "application/octet-stream", nil)
			mustOK(t, err)
		}
		gen := 0
		pass := func(name string, changed int, pf string) {
			gen++
			for i := range changed {
				k := (i * 7919) % n
				_, err := s.PutObject("b", fmt.Sprintf("o%07d", k), genRandomBytes(int64(k)+int64(n)*int64(gen), size), "application/octet-stream", nil)
				mustOK(t, err)
			}
			var stop func()
			if pf != "" {
				fh, _ := os.Create(pf)
				pprof.StartCPUProfile(fh)
				runtime.GC()
				bh, _ := os.Create(strings.TrimSuffix(pf, ".pprof") + ".base")
				pprof.Lookup("allocs").WriteTo(bh, 0)
				bh.Close()
				stop = func() {
					pprof.StopCPUProfile()
					fh.Close()
					mh, _ := os.Create(strings.TrimSuffix(pf, ".pprof") + ".alloc")
					pprof.Lookup("allocs").WriteTo(mh, 0)
					mh.Close()
				}
			}
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			var r0, r1 syscall.Rusage
			syscall.Getrusage(0, &r0)
			t0 := time.Now()
			idle := s.maintIdle()
			opt := defaultMaintOptions()
			df48LabReuse(&opt)
			rep, err := s.maintainOnline(t.Context(), opt)
			wall := time.Since(t0)
			syscall.Getrusage(0, &r1)
			runtime.ReadMemStats(&m1)
			if stop != nil {
				stop()
			}
			mustOK(t, err)
			cpu := time.Duration(r1.Utime.Nano()+r1.Stime.Nano()-r0.Utime.Nano()-r0.Stime.Nano())
			fmt.Printf("%d\t%d\t%s\t%d\t%.1f\t%.1f\t%.1f\t%d\t%d\t%v\t%d\t%d\t%d\t%d\t%d\t%d\n", n, size, name, changed, float64(wall.Microseconds())/1000, float64(cpu.Microseconds())/1000,
				float64(m1.TotalAlloc-m0.TotalAlloc)/(1<<20), rep.MarkMicros, rep.ScanMS, idle, rep.CandidatePacks, rep.PacksWritten, rep.PacksRetired, rep.ChunksDeleted, rep.ManifestsDeleted, rep.BytesReclaimed)
		}
		pass("first", 0, "")
		pf := ""
		if prof != "" {
			pf = filepath.Join(prof, fmt.Sprintf("noop-%d-%d.pprof", n, size))
		}
		pass("noop", 0, pf)
		pass("noop2", 0, "")
		for _, fr := range []int{1000, 100, 10} {
			pass(fmt.Sprintf("1/%d", fr), max(1, n/fr), "")
			pass("noop-after", 0, "")
		}
		mustOK(t, s.Close())
	}
}
