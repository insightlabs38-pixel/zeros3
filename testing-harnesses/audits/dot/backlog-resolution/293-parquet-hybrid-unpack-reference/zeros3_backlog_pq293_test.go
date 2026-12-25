package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type pq293Input struct {
	b        []byte
	width, n int
}

func TestBacklogPQ293HybridUnpack(t *testing.T) {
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
			var inputs []pq293Input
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
						in := pq293Input{bytes.Clone(v[1:]), w, n}
						inputs = append(inputs, in)
						x, hdr, pad, u, e := repPQhybridDecode(in.b, w, n)
						y, h2, p2, u2, ee := repPQhybrid293Word(in.b, w, n)
						z, h3, p3, u3, eee := repPQhybrid293Stream(in.b, w, n)
						if e != nil || ee != nil || eee != nil || u != u2 || u != u3 || !reflect.DeepEqual(x, y) || !reflect.DeepEqual(x, z) || !reflect.DeepEqual(hdr, h2) || !reflect.DeepEqual(hdr, h3) || !reflect.DeepEqual(pad, p2) || !reflect.DeepEqual(pad, p3) {
							t.Fatal("exact valid native runs", e, ee, eee)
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
				for j := 0; j < 3; j++ {
					mode := (rep + j) % 3
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for k := 0; k < 64; k++ {
						for _, in := range inputs {
							var out []uint32
							var e error
							switch mode {
							case 0:
								out, _, _, _, e = repPQhybridDecode(in.b, in.width, in.n)
							case 1:
								out, _, _, _, e = repPQhybrid293Word(in.b, in.width, in.n)
							case 2:
								out, _, _, _, e = repPQhybrid293Stream(in.b, in.width, in.n)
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
		})
	}
}
