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

func TestBacklogCopyNarrow448Geometry(t *testing.T) {
	r := rand.New(rand.NewPCG(448, 151))
	for range 500 {
		o := &rgOpt{bases: []int32{0, 1}}
		var pos int64
		for range 128 {
			pos += r.Int64N(33)
			n := 1 + r.Int64N(64)
			o.copies = append(o.copies, rgCopy{pos, n, r.Int64N(1 << 20), int32(r.IntN(2))})
			pos += n
		}
		old := o.copies
		var a, b rgPW
		a.layout(o)
		o.compactCopies()
		b.layout(o)
		if o.copies != nil || len(o.copies32) != len(old) || !bytes.Equal(a.b, b.b) {
			t.Fatal("exact layout wire")
		}
		for i, c := range old {
			if o.copyAt(i) != c {
				t.Fatal("exact layout row")
			}
		}
		h, h2 := 0, 0
		for j := range 256 {
			off := r.Int64N(pos + 1)
			if j%2 == 0 {
				off = min(pos, int64(j)*17)
			}
			h = rgFirstCopyFrom(old, off, h)
			h2 = rgFirstCopyFrom32(o.copies32, off, h2)
			if h != h2 {
				t.Fatal("exact hint", h, h2)
			}
		}
	}
	o := &rgOpt{copies: make([]rgCopy, 32)}
	o.copies[12] = rgCopy{tpos: math.MaxUint32 + 1, n: 1, off: 2}
	o.compactCopies()
	if o.copies == nil || o.copies32 != nil {
		t.Fatal("wide fallback")
	}
	q := []rgCopy32{{tpos: math.MaxUint32 - 1, n: 3, off: 0, base: 0}}
	if rgFirstCopyFrom32(q, 1<<32, 0) != 0 {
		t.Fatal("widened end")
	}
}
func TestBacklogCopyNarrow448Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	families := []struct {
		name  string
		paths []string
	}{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}},
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"DEX", []string{"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/loop-20302.dex"}},
	}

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
			var plan OptimizeState
			var narrowSeen int64
			for _, wide := range []bool{true, false} {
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
					var graph *rgGraph
					peakWide, peakNarrow := int64(0), int64(0)
					pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, Candidates: 3, Workers: 2, MinSaving: .01}, Profile: "mixed", Algorithm: "global", Discovery: "sketch", noCopyCompact: wide, observeDiscovery: func(g *rgGraph, v int32, found rgCandSet) { graph = g }}
					h0, m0 := rgProgHits.Load(), rgProgMisses.Load()
					at := time.Now()
					r, e := s.AuthorityOptimize(t.Context(), pol)
					if e != nil || r.Failed != 0 {
						t.Fatal(e, r.Failed)
					}
					elapsed := time.Since(at)
					if graph == nil {
						t.Fatal("missing native graph")
					}
					for _, nd := range graph.nodes {
						for _, o := range nd.opts {
							peakWide += int64(cap(o.copies)) * 32
							peakNarrow += int64(cap(o.copies32)) * 16
						}
					}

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
						plan = r.Planned
					} else {
						if len(out) != len(ref) || r.Planned != plan {
							t.Fatal("native plan changed", plan, r.Planned, len(ref), len(out))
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
					t.Logf("family=%s wide=%t peak_wide=%d peak_narrow=%d plan=%d native_records=%d hits=%d misses=%d elapsed=%s search_seconds=%.6f heap_MiB=%d", f.name, wide, peakWide, peakNarrow, r.Planned.Bytes, len(out), h, m, elapsed, r.SearchSeconds, r.HeapMiB)
				}(t)
			}
			if narrowSeen == 0 {
				t.Fatal("no actual narrow retained program observed")
			}
		})
	}
}
