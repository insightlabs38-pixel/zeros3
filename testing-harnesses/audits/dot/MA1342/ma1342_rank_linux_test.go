package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Linux mincore observes fixture pack residency without faulting it in.
func countMA1342Resident(t *testing.T, path string) (int, int) {
	f, e := os.Open(path)
	mustOK(t, e)
	defer f.Close()
	st, e := f.Stat()
	mustOK(t, e)
	m, e := syscall.Mmap(int(f.Fd()), 0, int(st.Size()), syscall.PROT_READ, syscall.MAP_SHARED)
	mustOK(t, e)
	defer syscall.Munmap(m)
	pages := (len(m) + os.Getpagesize() - 1) / os.Getpagesize()
	vec := make([]byte, pages)
	_, _, errno := syscall.Syscall(syscall.SYS_MINCORE, uintptr(unsafe.Pointer(&m[0])), uintptr(len(m)), uintptr(unsafe.Pointer(&vec[0])))
	runtime.KeepAlive(m)
	runtime.KeepAlive(vec)
	if errno != 0 {
		t.Fatal(errno)
	}
	live := 0
	for _, v := range vec {
		if v&1 != 0 {
			live++
		}
	}
	return live, pages
}

func TestMA1342IndependentColdSampler(t *testing.T) {
	for _, lane := range []struct{ n, size int }{{65536, 128}, {2048, 4096}, {128, 65536}} {
		t.Run(fmt.Sprintf("records-%d-bytes-%d", lane.n, lane.size), func(t *testing.T) {
			_, s := mustCreateLocalStore(t)
			defer s.Close()
			var bodies [][]byte
			keep := map[string]bool{}
			for i := range lane.n {
				b := b4Body(i, lane.size)
				if i%2 == 0 {
					b = df72Text(i, lane.size)
				}
				bodies = append(bodies, b)
				if i%7 != 0 {
					sha := sha256.Sum256(b)
					keep[hex.EncodeToString(sha[:])] = true
				}
			}
			p, _ := fb07AddRawPack(t, s, bodies...)
			live := liveSetFromMap(keep)
			us := s.packUsagesLive(live)
			if len(us) != 1 || us[0].ID != p.id || us[0].LiveRecords != len(keep) {
				t.Fatal("unexpected records")
			}
			u := us[0]
			fixture, err := os.ReadFile(p.path)
			mustOK(t, err)
			for _, limit := range []int64{rawPassSampleBytes} {
				for pair := range 7 {
					var f [2]float64
					var used [2]int64
					var errS [2]string
					for i := range 2 {
						mode := (pair + i) % 2
						cloneDir := t.TempDir()
						clonePath := filepath.Join(cloneDir, filepath.Base(p.path))
						mustOK(t, os.WriteFile(clonePath, fixture, 0600))
						ptr := p
						ptr.path = clonePath
						independent := &packState{packs: []packInfo{ptr}}
						u.idx = 0
						r := newRawSampler(independent, live, 0)
						runtime.GC()
						pf, e := os.Open(clonePath)
						mustOK(t, e)
						mustOK(t, pf.Sync())
						if _, _, e := syscall.Syscall6(syscall.SYS_FADVISE64, pf.Fd(), 0, 0, 4, 0, 0); e != 0 {
							t.Fatal(e)
						}
						mustOK(t, pf.Close())
						resident, pages := countMA1342Resident(t, clonePath)
						before, _ := df72IO()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						var scanCount int
						for range 1 {
							var e error
							var scans int
							if mode == 0 {
								f[mode], e = r.saving(u, limit)
							} else {
								f[mode], scans, e = r.ma1342StreamSaving(u, limit)
							}
							errS[mode] = fmt.Sprint(e)
							scanCount += scans
						}
						elapsed := time.Since(start)
						after, _ := df72IO()
						runtime.ReadMemStats(&b)
						afterPages, _ := countMA1342Resident(t, clonePath)
						mustOK(t, os.Remove(clonePath))
						used[mode] = r.read
						r.close()
						t.Logf("MA1342 n=%d size=%d limit=%d pair=%d mode=%d read=%d alloc=%d ns=%d scans=%d device_read=%d resident_before=%d resident_after=%d pages=%d", lane.n, lane.size, limit, pair, mode, r.read, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds(), scanCount, after-before, resident, afterPages, pages)
					}
					if f[0] != f[1] || used[0] != used[1] || errS[0] != errS[1] {
						t.Fatal("sample comparison changed", f, used, errS)
					}
				}
			}
		})
	}
}
