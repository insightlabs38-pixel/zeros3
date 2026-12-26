package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func seedHint1852(base []byte, cfg gf2MatchConfig) (hint, unique, seen int) {
	slots := len(base) * cfg.alignments / cfg.stride
	if slots < 65536 {
		return slots, 0, 0
	}
	sample := make(map[uint64]struct{}, 4096)
	for i := range 8 {
		end := len(base) - 9
		at := ((end - 64*cfg.stride) * i / 7) / cfg.stride * cfg.stride
		if at < 0 {
			at = 0
		}
		for j := range 64 {
			off := at + j*cfg.stride
			if off+8 >= len(base) {
				break
			}
			for shift := 0; shift < cfg.alignments; shift++ {
				sample[gf2Word(base, off*8+shift)] = struct{}{}
				seen++
			}
		}
	}
	hint = slots
	if len(sample)*4 <= seen {
		hint = max(4096, slots/8)
	}
	return hint, len(sample), seen
}
func TestBacklogNativeBitSeedDensity1852(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	ok(e)
	prior, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	corpus := os.Getenv("ZS_DOT_CORPUS1820")
	if corpus == "" {
		corpus = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3434/fixture"
	}
	a, e := os.ReadFile(filepath.Join(corpus, "curl-8.23.0.tar.gz"))
	ok(e)
	b, e := os.ReadFile(filepath.Join(corpus, "curl-8.24.0.tar.gz"))
	ok(e)
	makezip := func(data []byte, repeated bool) []byte {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		for i := range 32 {
			h := &zip.FileHeader{Name: fmt.Sprintf("part-%02d.go", i), Method: zip.Store}
			f, e := w.CreateHeader(h)
			ok(e)
			off := i * 65536
			if repeated {
				off = (i % 2) * 65536
			}
			_, e = f.Write(data[off : off+65536])
			ok(e)
		}
		ok(w.Close())
		return b.Bytes()
	}
	cases := []struct {
		name string
		a, b []byte
	}{
		{"real-gzip", a, b}, {"source-stored-zip", makezip(prior, false), makezip(src, false)}, {"repeated-stored-zip", makezip(prior, true), makezip(src, true)},
		{"mixed-real-repeated-tail", append(bytes.Clone(a[:1<<20]), bytes.Repeat(prior[:4096], 256)...), append(bytes.Clone(b[:1<<20]), bytes.Repeat(src[:4096], 256)...)},
	}
	cfg := gf2MatchConfig{alignments: 8, stride: 4, minimum: 8, extendBack: true, relative: true}
	cpu := func() int64 {
		var r syscall.Rusage
		ok(syscall.Getrusage(syscall.RUSAGE_SELF, &r))
		return r.Utime.Nano() + r.Stime.Nano()
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var want gf2Index
			var programSHA [][32]byte
			hint, u, n := seedHint1852(c.a, cfg)
			slots := len(c.a) * cfg.alignments / cfg.stride
			t.Logf("case=%s source_sha=%x target_sha=%x sample_unique=%d sample=%d slots=%d hint=%d", c.name, sha256.Sum256(c.a), sha256.Sum256(c.b), u, n, slots, hint)
			for trial := range 3 {
				for arm := range 3 {
					mode := (trial + arm) % 3
					runtime.GC()
					var m0, m1, m2 runtime.MemStats
					runtime.ReadMemStats(&m0)
					w0 := time.Now()
					c0 := cpu()
					var index gf2Index
					switch mode {
					case 0:
						index = gf2IndexSource(c.a, cfg)
					case 1:
						capacity, _, _ := seedHint1852(c.a, cfg)
						index = make(gf2Index, capacity)
						gf2IndexSourceRange(index, c.a, 0, len(c.a), cfg)
					case 2:
						index = make(gf2Index)
						gf2IndexSourceRange(index, c.a, 0, len(c.a), cfg)
					}
					c1 := cpu()
					w1 := time.Now()
					runtime.ReadMemStats(&m1)
					if want == nil {
						want = index
					} else if !reflect.DeepEqual(want, index) {
						t.Fatal("native exact seed keys and endpoints differ")
					}
					var mFrame runtime.MemStats
					runtime.ReadMemStats(&mFrame)
					var shas [][32]byte
					var copied int64
					start := time.Now()
					cpu0 := cpu()
					for off := 0; off < len(c.b); off += bitPatchFrameSize {
						p := c.b[off:min(off+bitPatchFrameSize, len(c.b))]
						prog, stats := gf2FrameProgram(c.a, p, index, cfg)
						copied += stats.copied
						shas = append(shas, sha256.Sum256(prog))
						got, e := bitPatchApplyFrame(prog, len(p), len(c.a), func(off, n int) ([]byte, error) {
							if off < 0 || n < 0 || off+n > len(c.a) {
								return nil, fmt.Errorf("base bounds")
							}
							return c.a[off : off+n], nil
						})
						ok(e)
						if !bytes.Equal(got, p) {
							t.Fatal("native target byte mismatch", off)
						}
					}
					cpu1 := cpu()
					elapsed := time.Since(start)
					runtime.ReadMemStats(&m2)
					if programSHA == nil {
						programSHA = shas
					} else if !reflect.DeepEqual(programSHA, shas) {
						t.Fatal("native exact programs differ")
					}
					t.Logf("mode=%d trial=%d unique=%d index_wall=%d index_cpu=%d index_alloc=%d frame_wall=%d frame_cpu=%d frame_alloc=%d copied=%d", mode, trial, len(index), w1.Sub(w0).Nanoseconds(), c1-c0, m1.TotalAlloc-m0.TotalAlloc, elapsed.Nanoseconds(), cpu1-cpu0, m2.TotalAlloc-mFrame.TotalAlloc, copied)
				}
			}
		})
	}
}
