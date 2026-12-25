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
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var backlogGzipSeek669 atomic.Int64

func cpu669() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogNativeGzipRoute669(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_669_ROOT")
	ts := os.Getenv("ZEROS3_BACKLOG_669_TS")
	get := func(p string) []byte {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("source=%s bytes=%d sha=%x", filepath.Base(p), len(b), sha256.Sum256(b))
		return b
	}
	a, b := get(filepath.Join(ts, "2.0.9.tgz")), get(filepath.Join(ts, "2.0.10.tgz"))
	c, d := get(filepath.Join(root, "canon126/fixtures/ersst-dev.npy.gz")), get(filepath.Join(root, "canon126/fixtures/ersst-hold.npy.gz"))
	g, e := gzip.NewReader(bytes.NewReader(a))
	if e != nil {
		t.Fatal(e)
	}
	raw, e := io.ReadAll(g)
	g.Close()
	if e != nil {
		t.Fatal(e)
	}
	procs := runtime.GOMAXPROCS(0)
	defer runtime.GOMAXPROCS(procs)
	for _, f := range []struct {
		name    string
		data    [][]byte
		targets int
	}{
		{"released-containers", [][]byte{a, b}, 2}, {"raw-coexist-control", [][]byte{a, b, raw}, 2}, {"scientific", [][]byte{c, d}, 2},
	} {
		t.Run(f.name, func(t *testing.T) {
			runtime.GOMAXPROCS(2)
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
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, AllowRep: true, Order: "oldest", MaxBases: 3, Candidates: 4, Workers: 2, MaxDepth: 3}, Profile: "archive", Locality: []int{0, 32}, FastReencode: true, Canonical: true}
			pol.noPlanCache = true
			report, e := s.AuthorityOptimize(t.Context(), pol)
			if e != nil || report.Failed != 0 {
				t.Fatal(e, report.Failed)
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
			t.Logf("actual canonical options=%d applied=%d stats=%+v", report.Options, report.Applied, report.Canon)
			for _, n := range []int{1, 2, 4} {
				runtime.GOMAXPROCS(n)
				for r := 0; r < 3; r++ {
					for j := 0; j < 2; j++ {
						arm := (r + j) % 2
						t.Setenv("ZEROS3_GZIP_SEQUENTIAL", fmt.Sprint(arm))
						var cpu, wall time.Duration
						var alloc uint64
						var seek, served int64
						for i := 0; i < f.targets; i++ {
							s.purgeReadCaches()
							if rc := s.rep.rc.Load(); rc != nil {
								rc.purge()
							}
							runtime.GC()
							var x, y runtime.MemStats
							runtime.ReadMemStats(&x)
							at, start := cpu669(), time.Now()
							before, repBefore := backlogGzipSeek669.Load(), s.rep.reads.Load()
							ent, m, e := s.headServed("b", fmt.Sprintf("v/%d", i))
							if e != nil {
								t.Fatal(e)
							}
							got, e := s.readServedRange(m, 0, ent.size)
							cpu += cpu669() - at
							wall += time.Since(start)
							runtime.ReadMemStats(&y)
							alloc += y.TotalAlloc - x.TotalAlloc
							seek += backlogGzipSeek669.Load() - before
							served += s.rep.reads.Load() - repBefore
							if e != nil || !bytes.Equal(got, f.data[i]) {
								t.Fatal("exact original whole", e)
							}
							off := int64((r*97123 + 17) % (len(got) - 4096))
							v, e := s.readServedRange(m, off, off+4096)
							if e != nil || !bytes.Equal(v, f.data[i][off:off+4096]) {
								t.Fatal("exact unchanged sparse range", e)
							}
						}
						t.Logf("gzip_route family=%s procs=%d round=%d arm=%d native_whole=%d actual_seek=%d cpu=%s wall=%s alloc=%d", f.name, n, r, arm, served, seek, cpu, wall, alloc)
					}
				}
			}
			verify, e := s.Verify(true)
			if e != nil || !verify.OK() {
				t.Fatal("native deep", e, verify.Issues)
			}
		})
	}
}
