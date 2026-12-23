package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

// This independent observer consumes actual CDC chunks. Its facts are
// advisory planner inputs, never authority proofs. Known length is required
// to reproduce the existing size-dependent region sampling level.
type ingest84Facts struct {
	sketch    authSketch
	params    rsParams
	features  []rsFeat
	lvl       uint8
	carry     []byte
	off, size int64
	digests   [][32]byte
	prices    []int64
	lengths   []int
}

func newIngest84Facts(n int64) *ingest84Facts {
	p := rsDefaultParams()
	return &ingest84Facts{params: p, lvl: p.level(n), sketch: authSketch{k: 16}, size: n}
}

// Visit only n starting positions in the existing contiguous window.
func ingest84Sketch(sk *authSketch, b []byte, n int) {
	n = min(n, len(b)-xdWindow+1)
	if n <= 0 {
		return
	}
	h := xdWindowHash(b)
	for i := 0; i < n; i++ {
		sk.add(xdMix(h))
		if i+1 < n {
			h = (h-(uint64(b[i])+1)*xdPow)*xdP + uint64(b[i+xdWindow]) + 1
		}
	}
}
func (f *ingest84Facts) feedSketch(b []byte) {
	// Only the windows crossing a CDC boundary need the copied bridge;
	// scan all interior windows directly in the native borrowed chunk.
	tail := len(f.carry)
	var bridge [2 * (rsWindow - 1)]byte
	copy(bridge[:], f.carry)
	prefix := min(len(b), rsWindow-1)
	copy(bridge[tail:], b[:prefix])
	w := bridge[:tail+prefix]
	start := max(0, tail-xdWindow+1)
	ingest84Sketch(&f.sketch, w[start:], tail-start)
	ingest84Sketch(&f.sketch, b, len(b)-xdWindow+1)
	f.features = rsScan(f.features, w, 0, min(tail, len(w)-rsWindow+1), f.off-int64(tail), &f.lvl, 2*f.params.MaxFeat)
	f.features = rsScan(f.features, b, 0, len(b)-rsWindow+1, f.off, &f.lvl, 2*f.params.MaxFeat)
	f.off += int64(len(b))
	if len(b) >= rsWindow-1 {
		f.carry = append(f.carry[:0], b[len(b)-rsWindow+1:]...)
	} else {
		n := min(rsWindow-1, len(w))
		f.carry = append(f.carry[:0], w[len(w)-n:]...)
	}
}

func (f *ingest84Facts) feed(b []byte) {
	f.feedSketch(b)
	// Native planner's stored price estimate for a previously absent chunk.
	// This intentionally measures the theoretical complete per-chunk facts;
	// it does not assume all physical encoders already computed this price.
	f.digests = append(f.digests, sha256.Sum256(b))
	f.prices = append(f.prices, packPriceLen(b)+packRecordBytes)
	f.lengths = append(f.lengths, len(b))
}
func (f *ingest84Facts) finish() ([]uint64, []rsFeat, uint8) {

	return f.sketch.out, rsNorm(f.features, f.lvl), f.lvl
}
func TestBacklogIngest84(t *testing.T) {
	root := os.Getenv("ZEROS3_INGEST84_ROOT")
	if root == "" {
		t.Fatal("actual corpus root required")
	}
	files, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(files)
	files = append(files, filepath.Join(root, "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"))
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			b, e := os.ReadFile(file)
			if e != nil {
				t.Fatal(e)
			}
			p := rsDefaultParams()
			want, fs, l, e := p.sketchFeaturesAt(bytes.NewReader(b), int64(len(b)), 16)
			if e != nil {
				t.Fatal(e)
			}
			for trial := 0; trial < 3; trial++ {
				runtime.GC()
				var a0, a1 runtime.MemStats
				runtime.ReadMemStats(&a0)
				before := time.Now()
				stock := newCDCChunker(bytes.NewReader(b))
				var price int64
				var count int
				var stockDigests [][32]byte
				for {
					q, e := stock.nextView()
					if e == io.EOF {
						break
					}
					if e != nil {
						t.Fatal(e)
					}
					stockDigests = append(stockDigests, sha256.Sum256(q))
					price += packPriceLen(q) + packRecordBytes
					count++
				}
				stock.release()
				fileAt, e := os.Open(file)
				if e != nil {
					t.Fatal(e)
				}
				sk, ss, ll, e := p.sketchFeaturesAt(fileAt, int64(len(b)), 16)
				fileAt.Close()
				if e != nil || !slices.Equal(want, sk) || !slices.Equal(fs, ss) || l != ll {
					t.Fatal("stock exact", e)
				}
				runtime.ReadMemStats(&a1)
				t.Logf("stock trial=%d chunks=%d sumprice=%d elapsed=%s alloc=%d", trial, count, price, time.Since(before), a1.TotalAlloc-a0.TotalAlloc)

				runtime.GC()
				var m, n runtime.MemStats
				runtime.ReadMemStats(&m)
				at := time.Now()
				f := newIngest84Facts(int64(len(b)))
				c := newCDCChunker(bytes.NewReader(b))
				for {
					q, e := c.nextView()
					if e == io.EOF {
						break
					}
					if e != nil {
						t.Fatal(e)
					}
					f.feed(q)
				}
				c.release()
				got, gf, gl := f.finish()
				elapsed := time.Since(at)
				runtime.ReadMemStats(&n)
				if !slices.Equal(f.digests, stockDigests) || f.off != f.size || !slices.Equal(want, got) || !slices.Equal(fs, gf) || l != gl {
					t.Fatal("native streaming facts differ")
				}
				off := 0
				for i, k := range f.lengths {
					q := b[off : off+k]
					if f.digests[i] != sha256.Sum256(q) || f.prices[i] != packPriceLen(q)+packRecordBytes {
						t.Fatal("native chunk price/digest differs")
					}
					off += k
				}
				if off != len(b) {
					t.Fatal("coverage differs")
				}
				t.Logf("trial=%d bytes=%d chunks=%d feature=%d level=%d elapsed=%s alloc=%d", trial, len(b), len(f.lengths), len(gf), gl, elapsed, n.TotalAlloc-m.TotalAlloc)
			}
		})
	}
}
