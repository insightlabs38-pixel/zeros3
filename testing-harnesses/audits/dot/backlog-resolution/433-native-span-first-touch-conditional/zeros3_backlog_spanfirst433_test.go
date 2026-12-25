package main

import (
	"bytes"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func sp420Panel(t *testing.T, s *Store, objs []heat93Object, form, mode string, n int) {
	t.Helper()
	for rep := range 3 {
		for j := range 2 {
			candidate := (rep+j)%2 == 1
			c := newWinCache(16 << 20)
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			at, ct := time.Now(), heat93CPU()
			for i := range 96 {
				o := objs[i%len(objs)]
				off := int64((i*97123 + 17) % (len(o.raw) - n))
				if mode == "cold-unaligned" { // ensure no whole block for the 4KiB lane
					if n == 4096 && off%4096 == 0 {
						off++
					}
				} else if mode == "aligned-hot" {
					off = int64(32768 + (i%4)*4096)
				}
				if off+int64(n) > int64(len(o.raw)) {
					t.Fatal("fixture")
				}
				_, m, e := s.headServed("b", o.key)
				if e != nil {
					t.Fatal(e)
				}
				rng := byteRange{off, off + int64(n) - 1}
				open := func(q byteRange) objectReader { return s.openBodyReaderFor(m, q, false) }
				var rd objectReader
				if candidate {
					rd = s.openSpans(c, m, rng, open)
				} else {
					rd = s.openSpans433Stock(c, m, rng, open)
				}
				p := make([]byte, 0, n)
				for {
					b, e := rd.next()
					p = append(p, b...)
					if e == io.EOF {
						break
					}
					if e != nil {
						rd.close()
						t.Fatal(e)
					}
				}
				rd.close()
				if !bytes.Equal(p, o.raw[off:off+int64(n)]) {
					t.Fatal("exact span", form, mode, n, off)
				}
			}
			wall, cpu := time.Since(at), heat93CPU()-ct
			runtime.ReadMemStats(&z)
			t.Logf("form=%s mode=%s size=%d rep=%d candidate=%t reads=96 wall=%s cpu=%s alloc=%d hits=%d misses=%d kept=%d", form, mode, n, rep, candidate, wall, cpu, z.TotalAlloc-a.TotalAlloc, c.st.spanHits.Load(), c.st.spanMisses.Load(), c.st.spanKept.Load())
		}
	}
}
func TestBacklogSpanFirst433(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	objs := heat93Source(t, root)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	for _, o := range objs {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(o.raw), true, ingestOptions{size: int64(len(o.raw)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", o.key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true}, Profile: "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true}
	out, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || out.Failed != 0 {
		t.Fatal(e, out.Failed)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	heat93Verify(t, s)
	for _, form := range []string{"archive", "materialized"} {
		if form == "materialized" {
			for _, o := range objs {
				if e = s.AuthorityRevert(o.sha); e != nil {
					t.Fatal(e)
				}
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			heat93Verify(t, s)
		}
		for _, n := range []int{64, 4096} {
			sp420Panel(t, s, objs, form, "cold-unaligned", n)
			sp420Panel(t, s, objs, form, "aligned-hot", n)
		}
	}
	heat93Verify(t, s)
}
