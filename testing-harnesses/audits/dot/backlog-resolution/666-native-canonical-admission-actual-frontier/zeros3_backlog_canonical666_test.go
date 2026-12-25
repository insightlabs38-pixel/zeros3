package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu666() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogNativeCanonicalAdmission666(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_666_ROOT")
	ts := os.Getenv("ZEROS3_BACKLOG_666_TS")
	get := func(p string) []byte {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("source=%s bytes=%d sha=%x", filepath.Base(p), len(b), sha256.Sum256(b))
		return b
	}
	unzip := func(b []byte) []byte {
		r, e := gzip.NewReader(bytes.NewReader(b))
		if e != nil {
			t.Fatal(e)
		}
		v, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	a, b := get(filepath.Join(ts, "2.0.9.tgz")), get(filepath.Join(ts, "2.0.10.tgz"))
	c, d := get(filepath.Join(root, "canon126/fixtures/ersst-dev.npy.gz")), get(filepath.Join(root, "canon126/fixtures/ersst-hold.npy.gz"))
	for _, f := range []struct {
		name string
		data [][]byte
	}{
		{"released-containers", [][]byte{a, b}}, {"cross-format-raw-control", [][]byte{a, b, unzip(a)}}, {"scientific-containers", [][]byte{c, d}},
	} {
		t.Run(f.name, func(t *testing.T) {
			for _, canonical := range []bool{false, true} {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				s.writeBinaryManifests = true
				if e = s.ensureFeature(agFeature); e != nil {
					t.Fatal(e)
				}
				for i, body := range f.data {
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", fmt.Sprintf("v/%d", i), ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, AllowRep: true, Order: "oldest", MaxBases: 3, Candidates: 4, Workers: 2, MaxDepth: 3}, Profile: "archive", Locality: []int{0, 32}, FastReencode: true, Canonical: canonical}
				pol.noPlanCache = true
				start, cpu := time.Now(), cpu666()
				r, e := s.AuthorityOptimize(t.Context(), pol)
				opt, used := time.Since(start), cpu666()-cpu
				if e != nil || r.Failed != 0 {
					t.Fatal("native optimizer", e, r.Failed)
				}
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				l, p := o447Bytes(t, dir)
				t.Logf("native_canonical family=%s canonical=%t options=%d planned=%d applied=%d bridges=%d read4k_model=%.3f whole_model=%.3f logical=%d physical=%d optimizer_cpu=%s optimizer_wall=%s canon_stats=%+v", f.name, canonical, r.Options, r.Planned.Bytes, r.Applied, r.Bridges, r.Planned.Cold4KUS, r.Planned.WholeUS, l, p, used, opt, r.Canon)
				for i, body := range f.data {
					key := fmt.Sprintf("v/%d", i)
					var cold, warm, whole time.Duration
					for j := 0; j < 8; j++ {
						off := int64((j*911237 + 79) % (len(body) - 4096))
						s.purgeReadCaches()
						if rc := s.rep.rc.Load(); rc != nil {
							rc.purge()
						}
						runtime.GC()
						start := cpu666()
						_, m, e := s.headServed("b", key)
						if e != nil {
							t.Fatal(e)
						}
						got, e := s.readServedRange(m, off, off+4096)
						cold += cpu666() - start
						if e != nil || !bytes.Equal(got, body[off:off+4096]) {
							t.Fatal("actual exact cold range", e)
						}
						start = cpu666()
						got, e = s.readServedRange(m, off, off+4096)
						warm += cpu666() - start
						if e != nil || !bytes.Equal(got, body[off:off+4096]) {
							t.Fatal("actual exact warm range", e)
						}
					}
					s.purgeReadCaches()
					if rc := s.rep.rc.Load(); rc != nil {
						rc.purge()
					}
					runtime.GC()
					start := cpu666()
					ent, m, e := s.headServed("b", key)
					if e != nil {
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, 0, ent.size)
					whole = cpu666() - start
					if e != nil || !bytes.Equal(got, body) {
						t.Fatal("native original compressed bytes", e)
					}
					t.Logf("canonical_read family=%s canonical=%t object=%d logical=%d cold8_cpu=%s warm8_cpu=%s whole_cpu=%s", f.name, canonical, i, len(body), cold, warm, whole)
				}
				o447Deep(t, s)
			}
		})
	}
}
