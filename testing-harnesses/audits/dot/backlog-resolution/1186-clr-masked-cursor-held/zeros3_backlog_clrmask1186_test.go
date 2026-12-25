package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"hash"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type mask1186Reader struct {
	r        io.ReaderAt
	h        hash.Hash
	calls, n int64
}

func (r *mask1186Reader) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(b, off)
	r.calls++
	r.n += int64(n)
	var a [24]byte
	binary.LittleEndian.PutUint64(a[:], uint64(off))
	binary.LittleEndian.PutUint64(a[8:], uint64(len(b)))
	binary.LittleEndian.PutUint64(a[16:], uint64(n))
	r.h.Write(a[:])
	return n, e
}
func cpu1186() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestBacklogCLRMask1186(t *testing.T) {
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1186_ROOT"), "*.dll"))
	if e != nil || len(files) != 5 {
		t.Fatal(e)
	}
	for _, p := range files {
		t.Run(filepath.Base(p), func(t *testing.T) {
			raw, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			f, e := repCLParse(bytes.NewReader(raw), int64(len(raw)), repCLLimits{})
			if e != nil {
				t.Fatal(e)
			}
			var golden [32]byte
			var calls, n int64
			var readSHA []byte
			run := func(arm, rot int, receipt bool) {
				maskedCursor1186 = arm != 0
				defer func() { maskedCursor1186 = false }()
				var r io.ReaderAt = bytes.NewReader(raw)
				rr := &mask1186Reader{r: r, h: sha256.New()}
				if receipt {
					r = rr
				}
				var out bytes.Buffer
				var lens []int
				var phaseStart time.Time
				var phaseCPU, phaseTime, phaseCost int64
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				cpu, at := cpu1186(), time.Now()
				rep, e := repCLEncodeAt(f, r, repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Observe: func(phase string) {
					if phase == "references" {
						phaseStart = time.Now()
						phaseCPU = cpu1186()
					}
					if phase == "hashes" {
						phaseTime = time.Since(phaseStart).Nanoseconds()
						phaseCost = cpu1186() - phaseCPU
					}
				}, Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { lens = append(lens, len(b)); _, e := out.Write(b); return e }})
				elapsed, cp := time.Since(at), cpu1186()-cpu
				runtime.ReadMemStats(&m1)
				if e != nil || phaseTime <= 0 {
					t.Fatal(e)
				}
				var geom []byte
				offsets := []int{0}
				for _, n := range lens {
					geom = binary.AppendUvarint(geom, uint64(n))
					offsets = append(offsets, offsets[len(offsets)-1]+n)
				}
				h := sha256.New()
				h.Write(rep.Meta)
				h.Write(geom)
				h.Write(out.Bytes())
				var digest [32]byte
				copy(digest[:], h.Sum(nil))
				if rot < 0 && arm == 0 {
					golden = digest
					calls, n, readSHA = rr.calls, rr.n, rr.h.Sum(nil)
				} else if golden != digest {
					t.Fatal("exact native canonical receipt")
				}
				if receipt && (calls != rr.calls || n != rr.n || !bytes.Equal(readSHA, rr.h.Sum(nil))) {
					t.Fatal("native exact ReaderAt receipt")
				}
				back, e := repCLDecodeFrom(rep.Meta, len(lens), func(i int) ([]byte, error) { return out.Bytes()[offsets[i]:offsets[i+1]:offsets[i+1]], nil })
				if e != nil || !bytes.Equal(back, raw) {
					t.Fatal("complete exact original", e)
				}
				t.Logf("clrmask1186 file=%s rot=%d arm=%d receipt=%t canonical=%x original=%x calls=%d bytes=%d readsha=%x cpu_ns=%d wall_ns=%d phase_cpu=%d phase_wall=%d alloc=%d", filepath.Base(p), rot, arm, receipt, digest, sha256.Sum256(raw), rr.calls, rr.n, rr.h.Sum(nil), cp, elapsed.Nanoseconds(), phaseCost, phaseTime, m1.TotalAlloc-m0.TotalAlloc)
			}
			run(0, -1, true)
			run(1, -1, true)
			for rot := 0; rot < 6; rot++ {
				for j := 0; j < 2; j++ {
					run((rot+j)%2, rot, false)
				}
			}
		})
	}
}
