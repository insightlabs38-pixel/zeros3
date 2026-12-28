package main

import (
	"bytes"
	"crypto/sha256"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type sparseProg2668 struct {
	p              *xdProg
	bitmap         []uint64
	prefix, values []uint32
}

func sparse2668(p *xdProg) (*sparseProg2668, int64, int) {
	n := 0
	for _, v := range p.res {
		if v != xdNoData {
			n++
		}
	}
	if n == 0 {
		return nil, p.size(), 0
	}
	words := (len(p.rel) + 63) / 64
	cost := int64(words*8 + words*4 + n*4 + 72)
	if int64(cap(p.res))*4-cost < 64 {
		return nil, p.size(), n
	}
	q := *p
	q.res = nil
	s := &sparseProg2668{p: &q, bitmap: make([]uint64, words), prefix: make([]uint32, words), values: make([]uint32, 0, n)}
	for i, v := range p.res {
		if v != xdNoData {
			s.bitmap[i/64] |= uint64(1) << uint(i%64)
			s.values = append(s.values, v)
		}
	}
	for i := 1; i < words; i++ {
		s.prefix[i] = s.prefix[i-1] + uint32(bits.OnesCount64(s.bitmap[i-1]))
	}
	return s, p.size() - int64(cap(p.res))*4 + cost, n
}
func (s *sparseProg2668) op(i int) (tpos, n int64, base int, off int64, data []byte) {
	tpos, n, base, off, data = s.p.op(i)
	if base < 0 {
		return
	}
	word := s.bitmap[i/64]
	mask := uint64(1) << uint(i%64)
	if word&mask != 0 {
		j := s.prefix[i/64] + uint32(bits.OnesCount64(word&(mask-1)))
		at := s.values[j]
		data = s.p.data[at : int64(at)+n : int64(at)+n]
	}
	return
}
func TestBacklogSparseResidualPrograms2668(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/workspace/scratch/59970b1bf780"
	old, e := os.ReadFile("/tmp/zs-base219/zeros3.go")
	must(e)
	current, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	type pair struct {
		name       string
		a, b       []byte
		controlled bool
	}
	pairs := []pair{{"actual-engine-source", old[:4<<20], current[:4<<20], false}}
	for _, name := range []string{"gofmt", "link"} {
		sub := "bin"
		if name == "link" {
			sub = "pkg/tool/linux_amd64"
		}
		a, e := os.ReadFile(filepath.Join(root, "zs-dot.xdz0Ui/toolchain/go", sub, name))
		must(e)
		b, e := os.ReadFile(filepath.Join(root, "zs-go128rc1/go", sub, name))
		must(e)
		pairs = append(pairs, pair{"actual-" + name, a[:min(len(a), 4<<20)], b[:min(len(b), 4<<20)], false})
	}
	a, e := os.ReadFile(filepath.Join(root, "zs-dot.xdz0Ui/resume0216/ma3820/tmp/input-blobs.pack"))
	must(e)
	b, e := os.ReadFile(filepath.Join(root, "zs-dot.xdz0Ui/resume0216/ma3820/tmp/full.pack"))
	must(e)
	pairs = append(pairs, pair{"actual-Git-pack", a, b, false})
	a = bytes.Clone(current[:2<<20])
	b = bytes.Clone(a)
	for i := 32; i < len(b)-4; i += 257 {
		b[i] ^= 1
		b[i+1] ^= 2
	}
	pairs = append(pairs, pair{"controlled-diagonal", a, b, true})
	for _, c := range pairs {
		t.Run(c.name, func(t *testing.T) {
			bs, ts := sha256.Sum256(c.a), sha256.Sum256(c.b)
			t.Logf("original input SHA=%x/%x bytes=%d/%d controlled=%t", bs, ts, len(c.a), len(c.b), c.controlled)
			index, e := dwDcoreBuildIndex([][]byte{c.a}, dwDcoreDefaultParams())
			must(e)
			ops := xdFromDw(index.Match(c.b))
			blob, _, e := xdEncodeOpsPol([]xdSrc{{sha: bs, data: c.a}}, ops, c.b, ts, xdEncOpts{span: 128 << 10, program: 128 << 10, coding: true, resid: true, demote: true})
			must(e)
			h, more, e := xdParseHeader(blob)
			must(e)
			if more {
				t.Fatal("incomplete native envelope")
			}
			var native []*xdProg
			var compact []*sparseProg2668
			var stockBytes, altBytes int64
			var resFrames, selected, operations, residuals int
			for i, f := range h.frames {
				p, e := xdLowerFrame(&h, i, blob[f.poff:f.poff+f.plen], nil)
				must(e)
				if p == nil {
					continue
				}
				q, cost, n := sparse2668(p)
				native = append(native, p)
				compact = append(compact, q)
				stockBytes += p.size()
				altBytes += cost
				operations += len(p.rel)
				residuals += n
				if n > 0 {
					resFrames++
				}
				if q != nil {
					selected++
					for j := range p.rel {
						t1, n1, b1, o1, d1 := p.op(j)
						t2, n2, b2, o2, d2 := q.op(j)
						if t1 != t2 || n1 != n2 || b1 != b2 || o1 != o2 || (d1 == nil) != (d2 == nil) || !bytes.Equal(d1, d2) {
							t.Fatal("exact opcode", i, j)
						}
					}
				}
			}
			if len(native) == 0 {
				t.Fatal("no actual frames")
			}
			rng := rand.New(rand.NewSource(17))
			type query struct{ f, i int }
			var queries []query
			for i := 0; i < 100000; i++ {
				f := rng.Intn(len(native))
				queries = append(queries, query{f, rng.Intn(len(native[f].rel))})
			}
			for rep := 0; rep < 4; rep++ {
				var wall [2]time.Duration
				var sum [2]int64
				for j := 0; j < 2; j++ {
					arm := (j + rep) % 2
					at := time.Now()
					for _, q := range queries {
						var a, b, off int64
						var k int
						var d []byte
						if arm == 1 && compact[q.f] != nil {
							a, b, k, off, d = compact[q.f].op(q.i)
						} else {
							a, b, k, off, d = native[q.f].op(q.i)
						}
						sum[arm] += a + b + off + int64(k) + int64(len(d))
						if len(d) > 0 {
							sum[arm] += int64(d[0])
						}
					}
					wall[arm] = time.Since(at)
				}
				if sum[0] != sum[1] {
					t.Fatal("query digest")
				}
				t.Logf("actual frames=%d residual frames=%d compact frames=%d operations=%d residual ops=%d stock charge=%d candidate=%d rep=%d projection wall=%v", len(native), resFrames, selected, operations, residuals, stockBytes, altBytes, rep, wall)
			}
		})
	}
}
