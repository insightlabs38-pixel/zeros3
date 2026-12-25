package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func equal446Ops(a, b []dwDcoreOp) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return false
	}
	for i, x := range a {
		y := b[i]
		if x.TPos != y.TPos || x.N != y.N || x.Base != y.Base || x.Off != y.Off || !bytes.Equal(x.Lit, y.Lit) {
			return false
		}
	}
	return true
}
func TestBacklogProgNarrow446Geometry(t *testing.T) {
	r := rand.New(rand.NewPCG(446, 151))
	base := make([]byte, 8192)
	target := make([]byte, 8192)
	for i := range base {
		base[i] = byte(r.Uint32())
		target[i] = byte(r.Uint32())
	}
	for rep := range 500 {
		var ops []dwDcoreOp
		pos := int64(0)
		for pos < int64(len(target)) {
			n := min(int64(1+r.IntN(64)), int64(len(target))-pos)
			b := r.IntN(3) - 1
			off := r.Int64N(int64(len(base)) - n + 1)
			ops = append(ops, dwDcoreOp{TPos: pos, N: n, Base: b, Off: off})
			pos += n
		}
		a, b := rgCompact(ops), rgCompact32(ops)
		if len(a) != len(b) || !equal446Ops(rgProgOps(a, target, [][]byte{base, base}), rgProgOps32(b, target, [][]byte{base, base})) {
			t.Fatal("exact narrow program", rep)
		}
		// Invalid tiling and copy index remain rejected, regardless of representation.
		if !equal446Ops(rgProgOps(a, target[:len(target)-1], [][]byte{base, base}), rgProgOps32(b, target[:len(target)-1], [][]byte{base, base})) {
			t.Fatal("exact tiling refusal")
		}
	}
	ops := make([]dwDcoreOp, 64)
	for i := range ops {
		ops[i] = dwDcoreOp{N: 1, Base: 0, Off: int64(i)}
	}
	for _, off := range []int64{math.MaxUint32 + 1, -1} {
		ops[31].Off = off
		g := &rgGraph{}
		o := &rgOpt{}
		g.keepProg(o, ops)
		if o.prog32 != nil || len(o.prog) != len(ops) || o.prog[31].off != off {
			t.Fatal("wide fallback", off)
		}
	}
	ops[31].Off = math.MaxUint32
	g := &rgGraph{}
	o := &rgOpt{}
	g.keepProg(o, ops)
	if len(o.prog32) != len(ops) || o.prog != nil || o.prog32[31].off != math.MaxUint32 || g.progBytes != 16*int64(len(ops)) {
		t.Fatal("exact width and conservative charge")
	}
}
func TestBacklogProgNarrow446Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	families := []struct {
		name  string
		paths []string
	}{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}},
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"DEX", []string{"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/loop-20302.dex"}},
	}
	defer func() { rgProgTamper = nil }()
	for _, f := range families {
		t.Run(f.name, func(t *testing.T) {
			var data [][]byte
			for _, p := range f.paths {
				b, e := os.ReadFile(filepath.Join(root, p))
				if e != nil {
					t.Fatal(e)
				}
				data = append(data, b)
			}
			var ref map[[32]byte][]byte
			var plan int64
			var narrowSeen int64
			for _, wide := range []bool{true, false} {
				// No-op on the original test hook retains the exact native wide representation.
				if wide {
					rgProgTamper = func([]rgProgOp) {}
				} else {
					rgProgTamper = nil
				}
				func(t *testing.T) {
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
					for i, b := range data {
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
						if e == nil {
							_, e = s.commitIngested("b", fmt.Sprintf("v/%d", i), ing, "application/octet-stream", nil, putCondition{})
						}
						done()
						if e != nil {
							t.Fatal(e)
						}
					}
					peakWide, peakNarrow := int64(0), int64(0)
					pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, Candidates: 3, Workers: 2, MinSaving: .01}, Profile: "mixed", Algorithm: "global", Discovery: "sketch", observeDiscovery: func(g *rgGraph, v int32, found rgCandSet) {
						w, n := int64(0), int64(0)
						for _, nd := range g.nodes {
							for _, o := range nd.opts {
								w += int64(cap(o.prog)) * 16
								n += int64(cap(o.prog32)) * 12
							}
						}
						peakWide = max(peakWide, w)
						peakNarrow = max(peakNarrow, n)
					}}
					h0, m0 := rgProgHits.Load(), rgProgMisses.Load()
					at := time.Now()
					r, e := s.AuthorityOptimize(t.Context(), pol)
					if e != nil || r.Failed != 0 {
						t.Fatal(e, r.Failed)
					}
					elapsed := time.Since(at)
					h, m := rgProgHits.Load()-h0, rgProgMisses.Load()-m0
					ids, e := s.authFiles()
					if e != nil {
						t.Fatal(e)
					}
					out := map[[32]byte][]byte{}
					for _, id := range ids {
						rec, e := s.authLoad(id)
						if e != nil || rec == nil {
							t.Fatal(e, id)
						}
						p, e := rec.marshal()
						if e != nil {
							t.Fatal(e)
						}
						out[id] = p
					}
					if wide {
						ref = out
						plan = r.Planned.Bytes
					} else {
						if len(out) != len(ref) || r.Planned.Bytes != plan {
							t.Fatal("native plan changed", plan, r.Planned.Bytes, len(ref), len(out))
						}
						for id, p := range out {
							if !bytes.Equal(p, ref[id]) {
								t.Fatal("native selected authority differs", id)
							}
						}
						narrowSeen += peakNarrow
					}
					if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
						t.Fatal(e)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					for i, b := range data {
						_, sm, e := s.headServed("b", fmt.Sprintf("v/%d", i))
						if e != nil {
							t.Fatal(e)
						}
						p, e := s.readServedRange(sm, 0, int64(len(b)))
						if e != nil || !bytes.Equal(p, b) {
							t.Fatal("exact whole", sha256.Sum256(b), e)
						}
						for j := range 32 {
							off := int64((j*97123 + 19) % (len(b) - 4096))
							p, e := s.readServedRange(sm, off, off+4096)
							if e != nil || !bytes.Equal(p, b[off:off+4096]) {
								t.Fatal("exact range", e)
							}
						}
					}
					if q, e := s.Verify(true); e != nil || !q.OK() {
						t.Fatal(e, q.Issues)
					}
					t.Logf("family=%s wide=%t peak_wide=%d peak_narrow=%d plan=%d native_records=%d hits=%d misses=%d elapsed=%s", f.name, wide, peakWide, peakNarrow, r.Planned.Bytes, len(out), h, m, elapsed)
				}(t)
			}
			if narrowSeen == 0 {
				t.Fatal("no actual narrow retained program observed")
			}
		})
	}
}
