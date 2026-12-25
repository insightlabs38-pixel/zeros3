package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
)

func cpu1002() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestBacklogMD5Cost1002(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1002_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{4 << 10, 128 << 10, 768 << 10} {
		if !s.segFor(ingestOptions{size: int64(n)}) {
			t.Fatal("not actual known-sized segment route", n)
		}
		for _, family := range []int{1, 8, 64} {
			body := func(i int) []byte { off := (i * 65537) % (len(raw) - n); return raw[off : off+n] }
			// Warm actual ordinary native objects. All subsequent ingest operations still
			// compute both promised flat digests and commit normally.
			for i := range family {
				b := body(i)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(n), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("seed/%d/%d/%d", n, family, i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			const reps = 64
			for trial := 0; trial < 4; trial++ {
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				var ingestCPU, commitCPU, md5CPU, shaCPU int64
				exact := make(map[[32]byte][16]byte)
				var repeats int
				for i := range reps {
					b := body(i % family)
					done := s.beginOp()
					at := cpu1002()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(n), overlapFlush: true})
					ingestCPU += cpu1002() - at
					if e != nil {
						done()
						t.Fatal(e)
					}
					at = cpu1002()
					_, e = s.commitIngested("b", fmt.Sprintf("test/%d/%d/%d", n, family, i%8), ing, "application/octet-stream", nil, putCondition{})
					commitCPU += cpu1002() - at
					done()
					if e != nil {
						t.Fatal(e)
					}
					if old, ok := exact[ing.objSHA256]; ok {
						if old != ing.etagMD5 {
							t.Fatal("exact repeated digest")
						}
						repeats++
					}
					exact[ing.objSHA256] = ing.etagMD5
				}
				runtime.ReadMemStats(&m1)
				var mdSink byte
				at := cpu1002()
				for i := range reps {
					b := body(i % family)
					sum := md5.Sum(b)
					mdSink += sum[i%len(sum)]
				}
				md5CPU = cpu1002() - at
				var shaSink byte
				at = cpu1002()
				for i := range reps {
					b := body(i % family)
					sum := sha256.Sum256(b)
					shaSink += sum[i%len(sum)]
				}
				shaCPU = cpu1002() - at
				// Independent whole digest check: prevent dead-code elimination of the
				// measurements and verify every family member without substituting it.
				h := sha256.New()
				for i := range family {
					b := body(i)
					a, c := sha256.Sum256(b), md5.Sum(b)
					if got, ok := exact[a]; !ok || got != c {
						t.Fatal("original exact")
					}
					h.Write(a[:])
					h.Write(c[:])
				}
				t.Logf("md5cost1002 size=%d family=%d trial=%d requests=%d repeat_in_trial=%d ingest_cpu_ns=%d commit_cpu_ns=%d md5_cpu_ns=%d sha_cpu_ns=%d allocated=%d sink=%d/%d identity=%x", n, family, trial, reps, repeats, ingestCPU, commitCPU, md5CPU, shaCPU, m1.TotalAlloc-m0.TotalAlloc, mdSink, shaSink, h.Sum(nil))
			}
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native deep", e, vr.Issues)
	}
}
