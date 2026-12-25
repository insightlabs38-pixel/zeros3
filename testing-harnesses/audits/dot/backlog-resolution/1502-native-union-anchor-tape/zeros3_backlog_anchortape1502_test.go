package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
	"unsafe"
)

type anchor1502 struct {
	mixed uint64
	pos   uint32
}
type tapeKey1502 struct {
	h    [32]byte
	win  int
	bits uint
}
type tapeCache1502 struct {
	limit, held            int
	by                     map[tapeKey1502][]anchor1502
	hits, misses, refusals int
}

func (c *tapeCache1502) get(x *dwDcoreIndex, b []byte) ([]anchor1502, bool) {
	key := tapeKey1502{sha256.Sum256(b), x.p.Window, x.nbits}
	if t, ok := c.by[key]; ok {
		c.hits++
		return t, true
	}
	c.misses++
	w := x.p.Window
	if len(b) < w {
		return nil, true
	}
	unit := int(unsafe.Sizeof(anchor1502{}))
	capMax := (c.limit - c.held) / unit
	expected := min(len(b)-w+1, (len(b)>>x.nbits)+128)
	if capMax < expected {
		c.refusals++
		return nil, false
	}
	out := make([]anchor1502, 0, expected)
	h := x.hash0(b)
	for i := 0; ; i++ {
		if x.sampled(h) {
			if len(out) == cap(out) {
				n := min(capMax, max(1, 2*cap(out)))
				if n <= len(out) {
					c.refusals++
					return nil, false
				}
				next := make([]anchor1502, len(out), n)
				copy(next, out)
				out = next
			}
			out = append(out, anchor1502{dwDcore_mix64(h), uint32(i)})
		}
		if i+w >= len(b) {
			break
		}
		h = dwDcore_rollNext(h, b[i], b[i+w], w)
	}
	c.held += cap(out) * unit
	c.by[key] = out
	return out, true
}
func buildTape1502(bases [][]byte, p dwDcoreParams, c *tapeCache1502) (*dwDcoreIndex, error) {
	if p.Step != 0 || !p.valid() || len(bases) > dwDcore_maxBases {
		return nil, dwDcoreErrParams
	}
	sizes := make([]int64, len(bases))
	for i, b := range bases {
		sizes[i] = int64(len(b))
	}
	starts, total, e := dwDcore_layout(sizes)
	if e != nil {
		return nil, e
	}
	x := &dwDcoreIndex{p: p, bases: bases, starts: starts, total: total}
	x.density()
	tb := x.tableBits()
	x.table = make([]uint64, 1<<tb)
	x.tmask = 1<<tb - 1
	x.tshift = 64 - tb
	for bi, b := range bases {
		a, ok := c.get(x, b)
		if !ok {
			x.indexBase(bi, b)
			continue
		}
		for i := 0; i < len(a); i += 64 {
			q := a[i:min(i+64, len(a))]
			var hs [64]uint64
			var offs [64]int64
			for j, v := range q {
				hs[j] = v.mixed
				offs[j] = x.starts[bi] + int64(v.pos)
			}
			x.insertMixed(hs[:len(q)], offs[:len(q)])
		}
	}
	return x, nil
}
func checkedOps1502(t *testing.T, ops []dwDcoreOp, bases [][]byte, target []byte) {
	var at int64
	for _, o := range ops {
		if o.TPos != at || o.N < 1 || at+o.N > int64(len(target)) {
			t.Fatal("order")
		}
		var p []byte
		if o.Base < 0 {
			p = o.Lit
		} else {
			if o.Base >= len(bases) || o.Off < 0 || o.Off+o.N > int64(len(bases[o.Base])) {
				t.Fatal("bounds")
			}
			p = bases[o.Base][o.Off : o.Off+o.N]
		}
		if !bytes.Equal(p, target[at:at+o.N]) {
			t.Fatal("exact copy/literal")
		}
		at += o.N
	}
	if at != int64(len(target)) {
		t.Fatal("length")
	}
}
func TestBacklogAnchorTape1502(t *testing.T) {
	paths := []string{"/tmp/zs-base179/zeros3.go", "/tmp/zs-base183/zeros3.go", "/tmp/zs-base187/zeros3.go", os.Getenv("ZEROS3_DF191_SOURCE")}
	var raw [][]byte
	for _, path := range paths {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		raw = append(raw, b)
		t.Logf("pin %s bytes=%d sha=%x", path, len(b), sha256.Sum256(b))
	}
	seq := [][]int{{0, 1}, {0, 2}, {1, 0}, {2, 1}, {0, 1, 2}, {2, 0}, {0, 2}}
	for _, sz := range []int{512 << 10, 1 << 20, 3 << 20} {
		for _, budget := range []int{8 << 20, 24 << 20} {
			p := dwDcoreDefaultParams()
			var sources [][]byte
			for _, r := range raw {
				sources = append(sources, r[1<<20:(1<<20)+sz])
			}
			var checks [][32]byte
			var opChecks [][32]byte
			for arm := 0; arm < 2; arm++ {
				cand := arm == 1
				c := &tapeCache1502{limit: budget, by: map[tapeKey1502][]anchor1502{}}
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				var build, match time.Duration
				var buildAlloc, matchAlloc uint64
				for k, ord := range seq {
					var bases [][]byte
					for _, ix := range ord {
						bases = append(bases, sources[ix])
					}
					var b0, b1 runtime.MemStats
					runtime.ReadMemStats(&b0)
					at := time.Now()
					var x *dwDcoreIndex
					var e error
					if cand {
						x, e = buildTape1502(bases, p, c)
					} else {
						x, e = dwDcoreBuildIndex(bases, p)
					}
					build += time.Since(at)
					runtime.ReadMemStats(&b1)
					buildAlloc += b1.TotalAlloc - b0.TotalAlloc
					if e != nil {
						t.Fatal(e)
					}
					if c.held > budget {
						t.Fatal("cap", c.held, budget)
					}
					// Full canonical exact table and output comparison without keeping
					// old source/table arrays resident through the timed sequence.
					var checksum [32]byte
					h := sha256.New()
					var tmp [8]byte
					for _, v := range x.table {
						for i := range tmp {
							tmp[i] = byte(v >> (8 * i))
						}
						h.Write(tmp[:])
					}
					copy(checksum[:], h.Sum(nil))
					runtime.ReadMemStats(&b0)
					at = time.Now()
					ops := x.Match(sources[3])
					match += time.Since(at)
					runtime.ReadMemStats(&b1)
					matchAlloc += b1.TotalAlloc - b0.TotalAlloc
					checkedOps1502(t, ops, bases, sources[3])
					h.Reset()
					fmt.Fprintf(h, "%d/%d/%d/%d/%d/", x.nbits, x.step, x.Anchors, x.Dropped, len(ops))
					for _, o := range ops {
						fmt.Fprintf(h, "%d/%d/%d/%d/", o.TPos, o.N, o.Base, o.Off)
						h.Write(o.Lit)
					}
					var opHash [32]byte
					copy(opHash[:], h.Sum(nil))
					if cand {
						if checksum != checks[k] || opHash != opChecks[k] {
							t.Fatal("table or exact op", k)
						}
					} else {
						checks = append(checks, checksum)
						opChecks = append(opChecks, opHash)
					}
					// One direct exact fresh table equality check in each candidate cohort.
					if cand && k == len(seq)-1 {
						y, e := dwDcoreBuildIndex(bases, p)
						if e != nil || !slices.Equal(y.table, x.table) || !reflect.DeepEqual(y.Match(sources[3]), ops) {
							t.Fatal("direct equality", e)
						}
					}
				}
				runtime.ReadMemStats(&m1)
				t.Logf("anchortape1502 bytes=%d budget=%d candidate=%t build_ms=%.3f match_ms=%.3f alloc_with_checks=%d build_alloc=%d match_alloc=%d held=%d hits=%d misses=%d refused=%d", sz, budget, cand, float64(build.Microseconds())/1e3, float64(match.Microseconds())/1e3, m1.TotalAlloc-m0.TotalAlloc, buildAlloc, matchAlloc, c.held, c.hits, c.misses, c.refusals)
			}
		}
	}
}
