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

type pq292Prefix struct {
	data []byte
	n    int
}

func TestBacklogPQ292Widths(t *testing.T) {
	// Valid canonical miniblocks of every legal width, with a partial final
	// block and legal positive INT32 lengths. No invalid input simulation.
	for w := 0; w <= 32; w++ {
		for _, count := range []int{1, 33, 129} {
			p := binary.AppendUvarint(nil, 128)
			p = binary.AppendUvarint(p, 4)
			p = binary.AppendUvarint(p, uint64(count))
			start := int64(1000)
			var minD, mag int64
			if w == 1 {
				minD = -1
			} else if w > 1 {
				mag = (int64(1) << uint(w-1)) - 1
				minD = -mag
				start = max(start, mag)
			}
			p = binary.AppendVarint(p, start)
			if count > 1 {
				p = binary.AppendVarint(p, minD)
				for k := 0; k < 4; k++ {
					bw := 0
					if k*32 < count-1 {
						bw = w
					}
					p = append(p, byte(bw))
				}
				var out repPQbitWriter
				for k := 0; k < 4; k++ {
					bw := 0
					if k*32 < count-1 {
						bw = w
					}
					for j := 0; j < 32; j++ {
						delta := int64(0)
						if bw == 1 {
							if j%2 == 0 {
								delta = -1
							}
						}
						if bw > 1 {
							if j%2 == 0 {
								delta = -mag
							} else {
								delta = mag
							}
						}
						x := uint32(delta - minD)
						if bw == 0 {
							x = 0
						}
						out.put(x, bw)
					}
				}
				out.flush()
				p = append(p, out.out...)
			}
			a, n, e := repPQdeltaLengths292Stock(p, count)
			b, m, ee := repPQdeltaLengths(p, count)
			if e != nil || ee != nil || n != m || !reflect.DeepEqual(a, b) {
				t.Fatal("valid width/count", w, count, n, m, e, ee)
			}
		}
	}
}
func TestBacklogPQ292Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_292_ROOT")
	for _, name := range []string{"v1.0-NONE", "v1.0-snappy", "v1.0-zstd", "v2.0-NONE", "v2.0-snappy", "v2.0-zstd"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, name+".parquet"))
			if e != nil {
				t.Fatal(e)
			}
			lim := repStructuredParquetLimits()
			r := bytes.NewReader(raw)
			f, e := repPQOpen(r, int64(len(raw)), lim)
			if e != nil {
				t.Fatal(e)
			}
			a := repPQNewAnalyzer(r, f, lim)
			var prefixes []pq292Prefix
			total := 0
			for _, rg := range f.RowGroups {
				for _, c := range rg.Chunks {
					col := f.Columns[c.Col]
					spec := repPQcolSpec{Phys: col.Phys, TypeLen: col.TypeLen, MaxDef: col.MaxDef, MaxRep: col.MaxRep}
					e = f.Pages(r, &c, func(pg *repPQPage, h []byte) error {
						if pg.Enc != repPQEncDeltaLenBA {
							return fmt.Errorf("actual delta length page not present")
						}
						_, val, _, e := a.readPage(&c, pg, spec)
						if e != nil {
							return e
						}
						n := int(pg.NumValues)
						old, used, e := repPQdeltaLengths292Stock(val, n)
						now, used2, ee := repPQdeltaLengths(val, n)
						if e != nil || ee != nil || used != used2 || !reflect.DeepEqual(old, now) {
							return fmt.Errorf("actual length decode %v %v", e, ee)
						}
						prefixes = append(prefixes, pq292Prefix{bytes.Clone(val[:used]), n})
						total += n
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			if total != 6000 {
				t.Fatal("actual valid producer count", total)
			}
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i := 0; i < 128; i++ {
						for _, p := range prefixes {
							var x []int
							var e error
							if mode == 0 {
								x, _, e = repPQdeltaLengths292Stock(p.data, p.n)
							} else {
								x, _, e = repPQdeltaLengths(p.data, p.n)
							}
							if e != nil {
								t.Fatal(e)
							}
							runtime.KeepAlive(x)
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("family=%s actual_pages=%d values=%d rep=%d mode=%d wall=%s alloc=%d objects=%d", name, len(prefixes), total, rep, mode, elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			var recipe []byte
			var comps map[repPQID][]byte
			for i := 0; i < 2; i++ {
				comps = map[repPQID][]byte{}
				at := time.Now()
				var st repPQStats
				recipe, _, st, e = repPQEncode(bytes.NewReader(raw), int64(len(raw)), repPQOptions{Limits: lim, Target: 64 << 10}, func(_ string, id repPQID, b []byte) error { comps[id] = bytes.Clone(b); return nil })
				if e != nil || st.LogicalPages < 1 {
					t.Fatal("actual native logical recipe", e, st.LogicalPages)
				}
				ids := make([]repPQID, 0, len(comps))
				for h := range comps {
					ids = append(ids, h)
				}
				slices.SortFunc(ids, func(a, b repPQID) int { return bytes.Compare(a[:], b[:]) })
				h := sha256.New()
				for _, id := range ids {
					h.Write(id[:])
					h.Write(comps[id])
				}
				t.Logf("family=%s native_encode_rep=%d wall=%s recipe=%x components=%x logical_pages=%d", name, i, time.Since(at), sha256.Sum256(recipe), h.Sum(nil), st.LogicalPages)
			}
			get := func(id repPQID) ([]byte, error) {
				v, ok := comps[id]
				if !ok || sha256.Sum256(v) != [32]byte(id) {
					return nil, fmt.Errorf("component proof")
				}
				return v, nil
			}
			var out bytes.Buffer
			if e = repPQDecode(&out, recipe, get, lim); e != nil || !bytes.Equal(out.Bytes(), raw) {
				t.Fatal("native exact full decode", e)
			}
			for _, off := range []int64{0, 1000, int64(len(raw)) / 2, int64(len(raw)) - 4096} {
				out.Reset()
				if _, e = repPQDecodeRange(&out, recipe, get, off, 4096, lim); e != nil || !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
					t.Fatal("native range exact", off, e)
				}
			}
		})
	}
}
