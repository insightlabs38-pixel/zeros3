package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeVerifiedDiffWindows1805(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, dense := range []bool{true, false} {
		t.Run(fmt.Sprint(dense), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			v, e := s.VolumeCreate(32<<20, VolumeGeometry{Block: 4096, Fanout: 64})
			ok(e)
			body := make([]byte, 32<<20)
			for i := 0; i < len(body); i += len(src) {
				copy(body[i:], src)
			}
			w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
			ok(e)
			_, e = w.WriteAt(body, 0)
			ok(e)
			a, e := w.Commit()
			ok(e)
			ok(w.Close())
			edited := append([]byte(nil), body...)
			w, e = s.VolumeOpenWriter(v.Volume, a.Gen)
			ok(e)
			if dense {
				for i := 123; i < len(edited); i += 4096 {
					edited[i] ^= 1
				}
				_, e = w.WriteAt(edited, 0)
				ok(e)
			} else {
				for i := 0; i < len(edited); i += 65536 {
					edited[i+123] ^= 1
					_, e = w.WriteAt(edited[i:i+4096], int64(i))
					ok(e)
				}
			}
			b, e := w.Commit()
			ok(e)
			ok(w.Close())
			ar, e := s.VolumeOpenReader(v.Volume, a.Gen)
			ok(e)
			defer ar.Close()
			br, e := s.VolumeOpenReader(v.Volume, b.Gen)
			ok(e)
			defer br.Close()
			cand, _, e := s.VolumeChanges(v.Volume, a.Gen, b.Gen, 0, 0)
			ok(e)
			var total int64
			for _, r := range cand {
				total += r.Len
			}
			var want int64
			for i := range body {
				if body[i] != edited[i] {
					want++
				}
			}
			for trial := range 3 {
				for j := range 3 {
					window := []int{4096, 65536, 1 << 20}[(trial+j)%3]
					runtime.GC()
					var a0, a1 runtime.MemStats
					runtime.ReadMemStats(&a0)
					ts := time.Now()
					x, y := make([]byte, window), make([]byte, window)
					var changed, readCount int64
					for _, r := range cand {
						for off := r.Off; off < r.Off+r.Len; {
							n := min(int64(window), r.Off+r.Len-off)
							nx, e := ar.ReadAt(x[:n], off)
							ok(e)
							ny, e := br.ReadAt(y[:n], off)
							ok(e)
							if nx != int(n) || ny != int(n) || !bytes.Equal(x[:n], body[off:off+n]) || !bytes.Equal(y[:n], edited[off:off+n]) {
								t.Fatal("wrong byte")
							}
							for i := int64(0); i < n; i++ {
								if x[i] != y[i] {
									changed++
								}
							}
							readCount += 2 * n
							off += n
						}
					}
					elapsed := time.Since(ts)
					runtime.ReadMemStats(&a1)
					if changed != want || readCount != 2*total {
						t.Fatal(changed, want, readCount, total)
					}
					t.Logf("verifiedWindow1805 dense=%t rangeCount=%d mapBytes=%d window=%d trial=%d ns=%d alloc=%d changed=%d", dense, len(cand), total, window, trial, elapsed.Nanoseconds(), a1.TotalAlloc-a0.TotalAlloc, changed)
				}
			}
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
		})
	}
}
