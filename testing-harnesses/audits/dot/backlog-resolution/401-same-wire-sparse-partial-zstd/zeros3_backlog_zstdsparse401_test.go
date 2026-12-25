package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type zs401Models struct {
	sparse                    bool
	admitted, dense, expanded int
	last                      *repZSmatchModel
	wasSparse                 bool
}

func (p *zs401Models) finish() {
	if p.wasSparse && p.last != nil && p.last.sparse == nil {
		p.expanded++
	}
	p.last = nil
	p.wasSparse = false
}
func (p *zs401Models) acquire(window, span int64) *repZSmatchModel {
	p.finish()
	if !p.sparse || window <= 0 || window > repZSmodelMaxWindow || span <= 0 || span >= window || span > 384<<10 {
		p.dense++
		return repZSnewMatchModelSpan(window, span)
	}
	hb := uint(10)
	for int64(1)<<hb < window && hb < 22 {
		hb++
	}
	slots := uint32(1)
	for int64(slots) < 2*span {
		slots <<= 1
	}
	if int64(slots)*8 > int64(2)<<hb {
		p.dense++
		return repZSnewMatchModelSpan(window, span)
	}
	ring := uint32(1)
	for int64(ring) < min(window, span)+2*repZSmaxBlock {
		ring <<= 1
	}
	m := &repZSmatchModel{window: window, hbits: hb, prev: make([]uint32, ring), mask: ring - 1, lo: math.MaxInt64, sparse: make([]repZSshortHeadEntry, slots), probe: 16}
	p.admitted++
	p.last = m
	p.wasSparse = true
	return m
}
func TestBacklogZstdSparse401Model(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for _, span := range []int64{64 << 10, 128 << 10, 256 << 10, 384 << 10} {
		for _, absolute := range []int64{0, (1 << 32) - (128 << 10), (1 << 32) + 4096} {
			p := &zs401Models{sparse: true}
			a := repZSnewMatchModelSpan(8<<20, span)
			b := p.acquire(8<<20, span)
			if a.hbits != b.hbits || len(a.prev) != len(b.prev) {
				t.Fatal("hash/ring geometry")
			}
			v := &repZSblockView{buf: raw[:span], base: absolute, start: absolute, end: absolute + span}
			var queries int
			for q := absolute + 4; q+4 <= absolute+span; q += 97 {
				a.advance(v, q)
				b.advance(v, q)
				var aa, bb []int64
				a.walk(v, q, func(src int64) bool { aa = append(aa, src); return false })
				b.walk(v, q, func(src int64) bool { bb = append(bb, src); return false })
				if !slices.Equal(aa, bb) {
					t.Fatal("exact hash chain", span, absolute, q, aa, bb)
				}
				queries++
			}
			bytesA := 4 * (len(a.head) + len(a.prev))
			bytesB := 4*(len(b.head)+len(b.prev)) + 8*len(b.sparse)
			p.finish()
			t.Logf("actual_plain_span=%d absolute=%d exact_chain_queries=%d dense_bytes=%d sparse_bytes=%d expanded=%d", span, absolute, queries, bytesA, bytesB, p.expanded)
		}
	}
}
func TestBacklogZstdSparse401Native(t *testing.T) {
	for _, name := range []string{"source-4096.zst", "source-race-1024.zst"} {
		raw, e := os.ReadFile(filepath.Join("/tmp/zs235-corpus", name))
		if e != nil {
			t.Fatal(e)
		}
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		func() {
			defer s.Close()
			s.repEnsure()
			b := s.newRepBuilder(int64(len(raw)), nil, nil)
			defer b.close()
			b.sink.Abort()
			b.src.mem = make(map[[32]byte][]byte)
			b.sink = b.newSink()
			b.depth = 1
			b.seek = true
			b.canon = &repCanon{}
			defer b.canon.close()
			rep, e := b.encodeZstd(bytes.NewReader(raw), int64(len(raw)))
			if e != nil {
				t.Fatal(e)
			}
			id, e := b.finishRep(rep)
			if e != nil {
				t.Fatal(e)
			}
			if e = b.flush(); e != nil {
				t.Fatal(e)
			}
			if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
				t.Fatal("full native proof", e)
			}
			b.env.Cache = newRepReadCache(8 << 20)
			c := b.env.call(id, rep, 1, nil, io.Discard)
			sk, e := repSeekerOf(c)
			if e != nil {
				t.Fatal(e)
			}
			z, ok := sk.(*zsSeek)
			if !ok {
				t.Fatal("native seeker")
			}
			// Select actual native segments with short observed restart spans.
			var elig, control []int64
			for i, g := range z.segs {
				if g.block < 0 || g.n < 4096 {
					continue
				}
				f, fh := &z.s.Frames[g.frame], z.hdrs[g.frame]
				if fh.window < 1<<20 || !f.Blocks[g.block].Model {
					continue
				}
				base := z.segs[z.first[g.frame]].plain
				from := z.windowStart(f, fh, g, i, i+1, base)
				span := g.plain + repZSsegPlain(z.s, g) - from
				if span > 0 && span <= 384<<10 {
					if len(elig) < 24 {
						elig = append(elig, g.off+1)
					}
				} else if len(control) < 6 {
					control = append(control, g.off+1)
				}
			}
			qs := append(elig, control...)
			if len(qs) == 0 {
				// Real small-window/non-modeled negative control; still read exact
				// bytes and record actual admission (the large-window selection has no entries).
				for i := 1; i <= 8; i++ {
					qs = append(qs, int64(i*(len(raw)-4096)/9))
				}
				t.Log("no eligible large-window model ranges; ordinary exact control")
			}
			t.Logf("family=%s actual_short_span_ranges=%d long_controls=%d native_actual_segments=%d", name, len(elig), len(control), len(z.segs))
			for rep := 0; rep < 3; rep++ {
				for k := 0; k < 2; k++ {
					use := (rep+k)%2 == 1
					p := &zs401Models{sparse: use}
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					for _, off := range qs {
						var out bytes.Buffer
						if e = z.readRange401(c, off, 4096, &out, p); e != nil || !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
							t.Fatal("native short range exact", off, e)
						}
					}
					p.finish()
					wall := time.Since(at)
					runtime.ReadMemStats(&m1)
					t.Logf("family=%s rep=%d sparse_partial=%t ranges=%d admitted=%d expanded=%d dense=%d wall=%v allocated=%d", name, rep, use, len(qs), p.admitted, p.expanded, p.dense, wall, m1.TotalAlloc-m0.TotalAlloc)
				}
			}
		}()
	}
}
