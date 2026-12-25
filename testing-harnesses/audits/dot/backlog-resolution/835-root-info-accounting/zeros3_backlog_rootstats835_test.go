package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func rootStats835(s *Store, batch int) (n int64, count int) {
	f, e := os.Open(s.repRootsDir())
	if e != nil {
		return
	}
	defer f.Close()
	for {
		entries, err := f.ReadDir(batch)
		for _, entry := range entries {
			if _, ok := validRepRootName(entry.Name()); ok {
				if stat, e := entry.Info(); e == nil {
					n += stat.Size()
					count++
				}
			}
		}
		if err != nil {
			return
		}
	}
}
func TestBacklogRootStats835(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_835_ROOT"), "elf116-corpus/zstd-1.5.6.tar.gz"))
	if e != nil {
		t.Fatal(e)
	}
	for _, max := range []int{16, 128, 512} {
		t.Run(fmt.Sprint(max), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var original string
			roots := []string{}
			for i := 0; i < max; i++ {
				key := fmt.Sprintf("rep/%04d", i)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				ent, e := s.lookupObject("b", key)
				if e != nil {
					t.Fatal(e)
				}
				m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				if i == 0 {
					if e = s.repBuild(m); e != nil {
						t.Fatal(e)
					}
					original = m.ManifestUUID
				} else if !s.repCloneRoot(original, m) {
					t.Fatal("native clone", i)
				}
				roots = append(roots, m.ManifestUUID)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for epoch := 0; epoch < 2; epoch++ {
				if epoch == 1 {
					for i := max / 2; i < max; i++ {
						if e = s.retireRepRoot(roots[i]); e != nil {
							t.Fatal(e)
						}
					}
				}
				n, c := s.repRootBytes()
				expected := max
				if epoch == 1 {
					expected = max / 2
				}
				if c != expected || n <= 0 {
					t.Fatal("actual root count", c, n, expected)
				}
				start := time.Now()
				st, e := s.computeStats(statsScope{})
				if e != nil || st.RepresentationMetadataFileBytes != n {
					t.Fatal("exact native stats", e, st.RepresentationMetadataFileBytes, n)
				}
				t.Logf("root835 whole max=%d epoch=%d roots=%d bytes=%d stats_wall=%s", max, epoch, c, n, time.Since(start))
				for rep := 0; rep < 6; rep++ {
					for j := 0; j < 2; j++ {
						mode := (rep + j) % 2
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						cpu := cpu835()
						at := time.Now()
						var got int64
						var count int
						for r := 0; r < 8; r++ {
							if mode == 0 {
								got, count = s.repRootBytes()
							} else {
								got, count = rootStats835(s, 128)
							}
							if got != n || count != c {
								t.Fatal("fresh root accounting mismatch")
							}
						}
						wall := time.Since(at)
						cpu = cpu835() - cpu
						runtime.ReadMemStats(&b)
						t.Logf("root835 max=%d epoch=%d rep=%d mode=%d count=%d bytes=%d alloc=%d cpu=%s wall=%s", max, epoch, rep, mode, count, got, b.TotalAlloc-a.TotalAlloc, cpu, wall)
					}
				}
				// Full byte read of the first, last and middle native served objects;
				// the deep store verification proves all live representation bodies.
				for _, i := range []int{0, max / 2, max - 1} {
					ent, m, e := s.headServed("b", fmt.Sprintf("rep/%04d", i))
					if e != nil || ent.size != int64(len(raw)) {
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, 0, ent.size)
					if e != nil || !bytes.Equal(got, raw) {
						t.Fatal("exact native body", i, e)
					}
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", e, v.Issues)
			}
		})
	}
}
func cpu835() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
