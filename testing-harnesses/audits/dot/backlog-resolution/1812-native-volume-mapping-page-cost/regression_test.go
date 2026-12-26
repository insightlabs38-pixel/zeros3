package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeMappingPageCost1812(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, n := range []int{4096, 16384, 65536} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			v, e := s.VolumeCreate(int64(n)*8192, VolumeGeometry{Block: 4096, Fanout: 64})
			ok(e)
			w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
			ok(e)
			// Sparse native allocation changes, with genuine nonzero blocks mixed in.
			for i := range n {
				off := int64(i) * 8192
				if i%128 == 0 {
					at := (i * 13) % (len(src) - 4096)
					_, e = w.WriteAt(src[at:at+4096], off)
					ok(e)
				} else {
					ok(w.WriteZeroes(off, 4096))
				}
			}
			b, e := w.Commit()
			ok(e)
			ok(w.Close())
			want, _, e := s.VolumeChanges(v.Volume, v.Gen, b.Gen, 0, 0)
			ok(e)
			if len(want) != n {
				t.Fatal("actual fragmented native range count", len(want), n)
			}
			for i, x := range want {
				if x.Off != int64(i)*8192 || x.Len != 4096 {
					t.Fatal("range", x, i)
				}
			}
			run := func(limit int) ([]VolumeRange, int, int64, uint64) {
				runtime.GC()
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				st := time.Now()
				var out []VolumeRange
				var at int64
				pages := 0
				for {
					rows, next, e := s.VolumeChanges(v.Volume, v.Gen, b.Gen, at, limit)
					ok(e)
					out = append(out, rows...)
					pages++
					if next == 0 {
						break
					}
					if next <= at {
						t.Fatal("nonprogress")
					}
					at = next
				}
				ns := time.Since(st).Nanoseconds()
				runtime.ReadMemStats(&y)
				return out, pages, ns, y.TotalAlloc - x.TotalAlloc
			}
			for trial := range 3 {
				for arm := range 2 {
					limit := 0
					if (trial+arm)%2 == 1 {
						limit = 1024
					}
					out, pages, ns, alloc := run(limit)
					if !slices.Equal(want, out) {
						t.Fatal("page semantics", limit, len(out))
					}
					t.Logf("n=%d limit=%d trial=%d pages=%d ns=%d alloc=%d", n, limit, trial, pages, ns, alloc)
				}
			}
			r, e := s.VolumeOpenReader(v.Volume, b.Gen)
			ok(e)
			check := make([]byte, 4096)
			for i := 0; i < n; i += 128 {
				at := (i * 13) % (len(src) - 4096)
				_, e = r.ReadAt(check, int64(i)*8192)
				ok(e)
				if !bytes.Equal(check, src[at:at+4096]) {
					t.Fatal("source bytes")
				}
			}
			ok(r.Close())
			q, e := s.Verify(true)
			ok(e)
			if !q.OK() {
				t.Fatal(q.Issues)
			}
		})
	}
}
