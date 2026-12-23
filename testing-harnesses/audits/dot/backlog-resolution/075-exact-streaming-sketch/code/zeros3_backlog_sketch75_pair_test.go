package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

var sketch75StockPool = sync.Pool{New: func() any { b := make([]byte, 1<<20); return &b }}

func sketch75StockPlain(r io.ReaderAt, size int64, k int) ([]uint64, error) {
	sk := authSketch{k: k}
	var ring [xdWindow]byte
	var h uint64
	n := 0
	pb := sketch75StockPool.Get().(*[]byte)
	defer sketch75StockPool.Put(pb)
	buf := *pb
	for off := int64(0); off < size; {
		m, err := r.ReadAt(buf[:min(int64(len(buf)), size-off)], off)
		if m == 0 && err != nil {
			return nil, err
		}
		for _, c := range buf[:m] {
			if n >= xdWindow {
				h = (h-(uint64(ring[n%xdWindow])+1)*xdPow)*xdP + uint64(c) + 1
			} else {
				h = h*xdP + uint64(c) + 1
			}
			ring[n%xdWindow] = c
			n++
			if n >= xdWindow {
				sk.add(xdMix(h))
			}
		}
		off += int64(m)
	}
	return sk.out, nil
}
func (p rsParams) sketch75StockCombined(r io.ReaderAt, size int64, k int) ([]uint64, []rsFeat, uint8, error) {
	sk := authSketch{k: k}
	var ring [xdWindow]byte
	var h uint64
	n := 0
	lvl := p.level(size)
	var fs []rsFeat
	buf := make([]byte, rsWindow-1+1<<20)
	tail := 0
	for off := int64(0); off < size; {
		m, err := r.ReadAt(buf[tail:tail+int(min(1<<20, size-off))], off)
		if m == 0 && err != nil {
			return nil, nil, 0, err
		}
		for _, c := range buf[tail : tail+m] {
			if n >= xdWindow {
				h = (h-(uint64(ring[n%xdWindow])+1)*xdPow)*xdP + uint64(c) + 1
			} else {
				h = h*xdP + uint64(c) + 1
			}
			ring[n%xdWindow] = c
			n++
			if n >= xdWindow {
				sk.add(xdMix(h))
			}
		}
		w := buf[:tail+m]
		fs = rsScan(fs, w, 0, len(w)-rsWindow+1, off-int64(tail), &lvl, 2*p.MaxFeat)
		off += int64(m)
		tail = min(rsWindow-1, len(w))
		copy(buf, w[len(w)-tail:])
	}
	return sk.out, rsNorm(fs, lvl), lvl, nil
}
func (p rsParams) sketch75PoolCombined(r io.ReaderAt, size int64, k int) ([]uint64, []rsFeat, uint8, error) {
	sk := authSketch{k: k}
	var ring [xdWindow]byte
	var h uint64
	n := 0
	lvl := p.level(size)
	var fs []rsFeat
	pb := authSketchBufs.Get().(*[]byte)
	defer authSketchBufs.Put(pb)
	buf := *pb
	tail := 0
	for off := int64(0); off < size; {
		m, err := r.ReadAt(buf[tail:tail+int(min(1<<20, size-off))], off)
		if m == 0 && err != nil {
			return nil, nil, 0, err
		}
		for _, c := range buf[tail : tail+m] {
			if n >= xdWindow {
				h = (h-(uint64(ring[n%xdWindow])+1)*xdPow)*xdP + uint64(c) + 1
			} else {
				h = h*xdP + uint64(c) + 1
			}
			ring[n%xdWindow] = c
			n++
			if n >= xdWindow {
				sk.add(xdMix(h))
			}
		}
		w := buf[:tail+m]
		fs = rsScan(fs, w, 0, len(w)-rsWindow+1, off-int64(tail), &lvl, 2*p.MaxFeat)
		off += int64(m)
		tail = min(rsWindow-1, len(w))
		copy(buf, w[len(w)-tail:])
	}
	return sk.out, rsNorm(fs, lvl), lvl, nil
}
func sketch75CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func TestBacklogSketch75SameProcess(t *testing.T) {
	root := os.Getenv("ZEROS3_SKETCH75_ROOT")
	var files []string
	paths, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(paths)
	files = append(files, paths[:min(3, len(paths))]...)
	files = append(files, filepath.Join(root, "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"))
	p := rsDefaultParams()
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			b, e := os.ReadFile(file)
			if e != nil {
				t.Fatal(e)
			}
			ws, wf, wl, e := p.sketch75StockCombined(bytes.NewReader(b), int64(len(b)), 16)
			if e != nil {
				t.Fatal(e)
			}
			for trial := 0; trial < 5; trial++ {
				for x := 0; x < 3; x++ {
					arm := (trial + x) % 3
					runtime.GC()
					_, _ = authSketchAt(bytes.NewReader(b[:32]), 32, 16)
					_, _ = sketch75StockPlain(bytes.NewReader(b[:32]), 32, 16)
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					at, cpu := time.Now(), sketch75CPU()
					var got []uint64
					var fs []rsFeat
					var l uint8
					var er error
					switch arm {
					case 0:
						got, fs, l, er = p.sketch75StockCombined(bytes.NewReader(b), int64(len(b)), 16)
					case 1:
						got, fs, l, er = p.sketch75PoolCombined(bytes.NewReader(b), int64(len(b)), 16)
					case 2:
						got, fs, l, er = p.sketchFeaturesAt(bytes.NewReader(b), int64(len(b)), 16)
					}
					wall, used := time.Since(at), sketch75CPU()-cpu
					runtime.ReadMemStats(&after)
					if er != nil || l != wl || !slices.Equal(got, ws) || !slices.Equal(fs, wf) {
						t.Fatal("native streaming result differs", er)
					}
					t.Logf("trial=%d arm=%d bytes=%d wall=%s cpu=%s alloc=%d", trial, arm, len(b), wall, used, after.TotalAlloc-before.TotalAlloc)
				}
			}
		})
	}
	// A high-density repeated and periodic control forces the existing adaptive
	// region sample bound, including across source read and buffer boundaries.
	for _, b := range [][]byte{bytes.Repeat([]byte{0}, (2<<20)+37), bytes.Repeat([]byte("0123456789abcdef"), 140001)} {
		a, f, l, e := p.sketch75StockCombined(bytes.NewReader(b), int64(len(b)), 16)
		if e != nil {
			t.Fatal(e)
		}
		x, y, z, e := p.sketchFeaturesAt(bytes.NewReader(b), int64(len(b)), 16)
		if e != nil || !slices.Equal(a, x) || !slices.Equal(f, y) || l != z {
			t.Fatal("repeated/periodic native oracle mismatch")
		}
	}
}
