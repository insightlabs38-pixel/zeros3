package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

type pq294Input struct {
	b        []byte
	width, n int
}

func TestBacklogPQ294Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_293_ROOT")
	for _, name := range []string{"v1.0-NONE", "v1.0-snappy", "v1.0-zstd", "v2.0-NONE", "v2.0-snappy", "v2.0-zstd"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, name+".parquet"))
			if e != nil {
				t.Fatal(e)
			}
			r := bytes.NewReader(raw)
			lim := repStructuredParquetLimits()
			f, e := repPQOpen(r, int64(len(raw)), lim)
			if e != nil {
				t.Fatal(e)
			}
			a := repPQNewAnalyzer(r, f, lim)
			var inputs []pq294Input
			total, packed := 0, 0
			for _, rg := range f.RowGroups {
				for _, c := range rg.Chunks {
					col := f.Columns[c.Col]
					spec := repPQcolSpec{Phys: col.Phys, TypeLen: col.TypeLen, MaxDef: col.MaxDef, MaxRep: col.MaxRep}
					e = f.Pages(r, &c, func(pg *repPQPage, h []byte) error {
						if !repPQdictEnc(pg.Enc) {
							return nil
						}
						_, v, _, e := a.readPage(&c, pg, spec)
						if e != nil {
							return e
						}
						w := int(v[0])
						n := int(pg.NumValues)
						in := pq294Input{bytes.Clone(v[1:]), w, n}
						inputs = append(inputs, in)
						x, hdr, pad, u, e := repPQhybrid294Stock(in.b, w, n)
						y, h2, p2, u2, ee := repPQhybridDecode(in.b, w, n)
						if e != nil || ee != nil || u != u2 || !reflect.DeepEqual(x, y) || !reflect.DeepEqual(hdr, h2) || !reflect.DeepEqual(pad, p2) {
							t.Fatal("exact valid native runs", e, ee)
						}
						total += n
						for _, h := range hdr {
							if h&1 != 0 {
								packed += int(h>>1) * 8
							}
						}
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			if len(inputs) == 0 || packed == 0 {
				t.Fatal("actual dictionary bit packing missing")
			}
			t.Logf("family=%s pages=%d native_values=%d packed_values_including_pad=%d", name, len(inputs), total, packed)
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for k := 0; k < 64; k++ {
						for _, in := range inputs {
							var out []uint32
							var e error
							if mode == 0 {
								out, _, _, _, e = repPQhybrid294Stock(in.b, in.width, in.n)
							} else {
								out, _, _, _, e = repPQhybridDecode(in.b, in.width, in.n)
							}

							if e != nil {
								t.Fatal(e)
							}
							runtime.KeepAlive(out)
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("family=%s mode=%d rep=%d actual_decode_wall=%s allocated=%d objects=%d", name, mode, rep, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			comps := map[repPQID][]byte{}
			at := time.Now()
			recipe, _, st, e := repPQEncode(bytes.NewReader(raw), int64(len(raw)), repPQOptions{Limits: lim, Target: 64 << 10}, func(_ string, id repPQID, b []byte) error { comps[id] = bytes.Clone(b); return nil })
			if e != nil || st.LogicalPages < 1 {
				t.Fatal("actual native representation", e, st.LogicalPages)
			}
			ids := make([]repPQID, 0, len(comps))
			for id := range comps {
				ids = append(ids, id)
			}
			slices.SortFunc(ids, func(a, b repPQID) int { return bytes.Compare(a[:], b[:]) })
			h := sha256.New()
			for _, id := range ids {
				h.Write(id[:])
				h.Write(comps[id])
			}
			t.Logf("family=%s native_recipe=%x components=%x pages=%d wall=%s", name, sha256.Sum256(recipe), h.Sum(nil), st.LogicalPages, time.Since(at))
			get := func(id repPQID) ([]byte, error) {
				v, ok := comps[id]
				if !ok || sha256.Sum256(v) != [32]byte(id) {
					return nil, fmt.Errorf("component proof")
				}
				return v, nil
			}
			var out bytes.Buffer
			if e = repPQDecode(&out, recipe, get, lim); e != nil || !bytes.Equal(out.Bytes(), raw) {
				t.Fatal("full native exact", e)
			}
			for _, off := range []int64{0, 1024, int64(len(raw)) / 2, int64(len(raw)) - 4096} {
				out.Reset()
				if _, e = repPQDecodeRange(&out, recipe, get, off, 4096, lim); e != nil || !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
					t.Fatal("native range", off, e)
				}
			}

		})
	}
}

func TestBacklogPQ294Widths(t *testing.T) {
	for w := 0; w <= 32; w++ {
		for _, n := range []int{5, 8, 31, 32, 1024} {
			group := (n + 7) / 8
			p := binary.AppendUvarint(nil, uint64(group*2+1))
			var bits repPQbitWriter
			mask := uint64(1)<<uint(w) - 1
			for j := 0; j < group*8; j++ {
				val := uint32(0)
				if j < n {
					val = uint32((uint64(j) * 0x9e3779b9) & mask)
				}
				bits.put(val, w)
			}
			bits.flush()
			p = append(p, bits.out...)
			a, b, c, d, e := repPQhybrid294Stock(p, w, n)
			aa, bb, cc, dd, ee := repPQhybridDecode(p, w, n)
			if e != nil || ee != nil || d != dd || !reflect.DeepEqual(a, aa) || !reflect.DeepEqual(b, bb) || !reflect.DeepEqual(c, cc) {
				t.Fatal("valid width/pad", w, n, e, ee)
			}
		}
	}
}
